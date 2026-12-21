package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"wiki/analyzer"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/pageviews"
)

var categoryNames = []string{
	"Низька увага (0–4999)",
	"Звичайна (5000–49999)",
	"Висока (50000–199999)",
	"Пікова (200000–1000000)",
}

func fail(code int, message string) {
	fmt.Fprintln(os.Stderr, "Помилка:", message)
	os.Exit(code)
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--" {
		os.Args = append(os.Args[:1], os.Args[2:]...)
	}

	if len(os.Args) < 2 {
		fail(2, "не вказано команду. Використайте help")
	}

	if os.Args[1] != "analyze" && os.Args[1] != "export-above-average" && len(os.Args) > 2 {
		fail(2, "зайві аргументи")
	}

	switch os.Args[1] {
	case "analyze":
		runAnalyze()
	case "export-above-average":
		runExportAboveAverage()
	case "help", "--help", "-h":
		printHelp()
	case "version":
		fmt.Println("Wiki Analyzer v2.0.0")
	default:
		fail(2, "невідома команда: "+os.Args[1])
	}
}

func printHelp() {
	fmt.Println("Wiki Analyzer — аналізатор переглядів Вікіпедії")
	fmt.Println("Варіант 11 — Перегляди Вікіпедії")
	fmt.Println("Доступні команди:")
	fmt.Println("  analyze --mode online --count 5 --subject \"Кібербезпека\"")
	fmt.Println("  analyze --mode online --count 5 --subject Wiki --seed 42 --save dataset.json")
	fmt.Println("  analyze --mode offline --input dataset.json")
	fmt.Println("  export-above-average --input dataset.json --output above-average.json")
	fmt.Println("  help")
	fmt.Println("  version")
	fmt.Println("Типовий режим: online")
	fmt.Println("Типовий вхідний файл offline: dataset.json")
	fmt.Println("  analyze --mode offline --report report.html")
	fmt.Println("--report доступний в обох режимах.")
	fmt.Println("Наявні файли не перезаписуються.")
}

func runAnalyze() {
	mode := flag.String("mode", "online", "Режим online або offline")
	count := flag.Int("count", 0, "Кількість днів")
	subject := flag.String("subject", "", "Назва статті")
	seed := flag.Int64("seed", 0, "Початкове значення генератора")
	save := flag.String("save", "", "Шлях нового JSON-файла")
	input := flag.String("input", "dataset.json", "Шлях вхідного JSON-файла")
	report := flag.String("report", "", "Шлях нового HTML-звіту")
	flag.CommandLine.Parse(os.Args[2:])

	if flag.NArg() > 0 {
		fail(2, "зайві аргументи")
	}

	provided := make(map[string]bool)

	flag.Visit(func(f *flag.Flag) {
		provided[f.Name] = true
	})

	if *mode != "online" && *mode != "offline" {
		fail(2, "невідомий режим")
	}

	if provided["save"] && strings.TrimSpace(*save) == "" {
		fail(2, "порожній шлях --save")
	}

	if provided["input"] && strings.TrimSpace(*input) == "" {
		fail(2, "порожній шлях --input")
	}
	if provided["report"] && strings.TrimSpace(*report) == "" {
		fail(2, "порожній шлях --report")
	}
	if provided["save"] && provided["report"] {
		savePath, saveErr := filepath.Abs(*save)
		reportPath, reportErr := filepath.Abs(*report)

		if saveErr != nil || reportErr != nil {
			fail(2, "некоректний шлях вихідного файла")
		}

		if strings.EqualFold(savePath, reportPath) {
			fail(2, "шляхи --save і --report мають відрізнятися")
		}
	}
	var dataset analyzer.Dataset
	var err error

	if *mode == "online" {
		if provided["input"] {
			fail(2, "--input заборонено в режимі online")
		}

		if *count < 5 || *count > 100 {
			fail(2, "кількість має бути від 5 до 100")
		}

		article := strings.TrimSpace(*subject)

		if article == "" {
			fail(2, "назва статті не може бути порожньою")
		}

		if len([]rune(article)) > 100 {
			fail(2, "назва статті не може перевищувати 100 символів")
		}

		dataset, err = obtainDataset(*mode, *input, *count, article, seed, provided["seed"])
		if err != nil {
			fail(1, err.Error())
		}
	} else {
		for _, name := range []string{
			"count", "subject", "seed", "save",
		} {
			if provided[name] {
				fail(2, "--"+name+" заборонено в режимі offline")
			}
		}

		dataset, err = obtainDataset(*mode, *input, 0, "", seed, false)
		if err != nil {
			fail(1, "читання "+*input+": "+err.Error())
		}
	}

	if err := dataset.Validate(); err != nil {
		fail(1, err.Error())
	}

	result, err := analyzer.Analyze(dataset.Values)
	if err != nil {
		fail(1, err.Error())
	}

	var jsonData, htmlData []byte

	if provided["save"] {
		jsonData, err = analyzer.EncodeDataset(dataset)
		if err != nil {
			fail(1, err.Error())
		}
	}

	if provided["report"] {
		htmlData, err = analyzer.RenderReport(
			dataset, result, *mode, time.Now(),
		)
		if err != nil {
			fail(1, "формування HTML: "+err.Error())
		}
	}

	printResult(dataset, result, *mode)

	if provided["save"] {
		if err := analyzer.WriteNewFile(*save, jsonData); err != nil {
			fail(1, "запис "+*save+": "+err.Error())
		}
		fmt.Println("JSON збережено:", *save)
	}

	if provided["report"] {
		if err := analyzer.WriteNewFile(*report, htmlData); err != nil {
			if provided["save"] {
				fail(1, "JSON збережено: "+*save+
					"; помилка запису HTML: "+err.Error())
			}
			fail(1, "запис HTML: "+err.Error())
		}
		fmt.Println("HTML-звіт збережено:", *report)
	}
}

func printResult(
	d analyzer.Dataset,
	result analyzer.AnalysisResult,
	mode string,
) {
	fmt.Println("Варіант 11 — Перегляди Вікіпедії")
	fmt.Println("Режим:", mode)
	fmt.Println("Стаття:", d.Subject)
	fmt.Println("Походження:", d.Source)
	fmt.Println("Час отримання:", d.ObtainedAt)
	fmt.Println("Одиниця:", d.Unit)

	if d.Seed != nil {
		fmt.Println("Seed:", *d.Seed)
	}

	fmt.Println("Дані:", d.Values)
	fmt.Println("Кількість днів:", result.Count)
	fmt.Println("Сума переглядів:", result.Sum)
	fmt.Println("Мінімум:", result.Min)
	fmt.Println("Максимум:", result.Max)
	fmt.Printf("Середнє: %.2f\n", result.Average)

	fmt.Println("Категорії:")

	for i, name := range categoryNames {
		fmt.Printf("  %s: %d\n", name, result.Categories[i])
	}

	fmt.Println("Повтори (вкладені цикли):")
	printRepeats(result.NestedCounts)

	fmt.Println("Повтори (map):")
	printRepeats(result.MapCounts)

	fmt.Printf(
		"Результати алгоритмів збігаються: %t\n",
		result.Match,
	)
}

func printRepeats(counts map[int]int) {
	values := analyzer.SortedRepeatValues(counts)

	if len(values) == 0 {
		fmt.Println("  Повторів немає")
		return
	}

	for _, value := range values {
		fmt.Printf("  %d — %d разів\n", value, counts[value])
	}
}

var generateValues = pageviews.Generate
var generateSeededValues = pageviews.GenerateWithSeed

func obtainDataset(mode, input string, count int, article string, seed *int64, hasSeed bool) (analyzer.Dataset, error) {
	if mode == "offline" {
		return analyzer.LoadDataset(input)
	}

	var values []int
	var err error
	var usedSeed *int64

	if hasSeed {
		values, err = generateSeededValues(count, article, *seed)
		usedSeed = seed
	} else {
		values, err = generateValues(count, article)
	}

	if err != nil {
		return analyzer.Dataset{}, fmt.Errorf("помилка генератора: %w", err)
	}

	if len(values) != count {
		return analyzer.Dataset{}, fmt.Errorf("генератор повернув неправильну кількість значень")
	}

	return analyzer.Dataset{
		SchemaVersion: 1,
		Variant:       11,
		Subject:       article,
		Values:        values,
		Unit:          "перегляди/добу",
		Source:        "generator",
		ObtainedAt:    time.Now().Format(time.RFC3339),
		Seed:          usedSeed,
	}, nil
}
