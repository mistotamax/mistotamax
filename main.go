package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"wiki/analyzer"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/pageviews"
)

var categoryNames = []string{"Низька увага (0–4999)", "Звичайна (5000–49999)", "Висока (50000–199999)", "Пікова (200000–1000000)"}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--" {
		os.Args = append(os.Args[:1], os.Args[2:]...)
	}

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Помилка: не вказано команду. Використайте help")
		os.Exit(2)
	}

	if os.Args[1] != "analyze" && len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "Помилка: зайві аргументи")
		os.Exit(2)
	}

	switch os.Args[1] {
	case "analyze":
		runAnalyze()
	case "help", "--help", "-h":
		printHelp()
	case "version":
		fmt.Println("Wiki Analyzer v1.0.0")
	default:
		fmt.Fprintln(os.Stderr, "Невідома команда:", os.Args[1])
		os.Exit(2)
	}
}

func printHelp() {
	fmt.Println("Wiki Analyzer — аналізатор переглядів Вікіпедії")
	fmt.Println("Варіант 11 — Перегляди Вікіпедії")
	fmt.Println("Доступні команди:")
	fmt.Println("  analyze --count 5 --subject \"Кібербезпека\" --seed 42")
	fmt.Println("  help")
	fmt.Println("  version")
	fmt.Println("  --day N — перегляди за номером дня")
}

func runAnalyze() {
	count := flag.Int("count", 0, "Кількість днів")
	subject := flag.String("subject", "", "Назва статті")
	seed := flag.Int64("seed", 0, "Початкове значення генератора")
	day := flag.Int("day", 0, "Номер дня")
	flag.CommandLine.Parse(os.Args[2:])
	if flag.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "Помилка: зайві аргументи")
		os.Exit(2)
	}

	if *count < 5 || *count > 100 {
		fmt.Fprintln(os.Stderr, "Помилка: кількість має бути від 5 до 100")
		os.Exit(2)
	}
	dayProvided := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "day" {
			dayProvided = true
		}
	})

	if dayProvided && (*day < 1 || *day > *count) {
		fmt.Fprintln(os.Stderr, "Помилка: номер дня поза діапазоном")
		os.Exit(2)
	}
	article := strings.TrimSpace(*subject)
	if article == "" {
		fmt.Fprintln(os.Stderr, "Помилка: назва статті не може бути порожньою")
		os.Exit(2)
	}
	if len([]rune(article)) > 100 {
		fmt.Fprintln(os.Stderr, "Помилка: назва статті не може перевищувати 100 символів")
		os.Exit(2)
	}
	var values []int
	var err error

	seedProvided := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "seed" {
			seedProvided = true
		}
	})

	if seedProvided {
		values, err = pageviews.GenerateWithSeed(*count, article, *seed)
	} else {
		values, err = pageviews.Generate(*count, article)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Помилка генератора:", err)
		os.Exit(1)
	}
	if len(values) != *count {
		fmt.Fprintf(os.Stderr, "Помилка: очікувалось %d значень, отримано %d\n", *count, len(values))
		os.Exit(1)
	}
	for i, v := range values {
		if v < 0 || v > 1000000 {
			fmt.Fprintf(os.Stderr, "Помилка: значення %d поза діапазоном (індекс %d)\n", v, i)
			os.Exit(1)
		}
	}
	result, err := analyzer.Analyze(values)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Помилка аналізу:", err)
		os.Exit(1)
	}
	fmt.Printf("Стаття: %s\nДані (переглядів/добу): %v\n", article, values)

	fmt.Println("Варіант 11 — Перегляди Вікіпедії")
	fmt.Println("Показник: перегляди статті за добу; одиниця: перегляди/добу; діапазон: 0–1000000")
	for _, name := range categoryNames {
		fmt.Println("Категорія:", name)
	}
	fmt.Println("Кількість днів:", result.Count)
	fmt.Println("Сума переглядів:", result.Sum)
	fmt.Println("Мінімум:", result.Min)
	fmt.Println("Максимум:", result.Max)
	fmt.Printf("Середнє: %.2f\n", result.Average)
	if dayProvided {
		input, err := analyzer.NewAnalysisInput(values)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		views, err := input.ViewsAt(*day - 1)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		fmt.Printf("День №%d: %d переглядів\n", *day, views)
	}
	fmt.Println("Категорії:")
	for i, name := range categoryNames {
		fmt.Printf("  %s: %d\n", name, result.Categories[i])
	}

	fmt.Println("Повтори (вкладені цикли):")
	foundNested := false
	for _, v := range analyzer.SortedRepeatValues(result.NestedCounts) {
		count := result.NestedCounts[v]
		if count > 1 {
			fmt.Printf("  %d — %d разів\n", v, count)
			foundNested = true
		}
	}
	if !foundNested {
		fmt.Println("  Повторів немає")
	}

	fmt.Println("Повтори (map):")
	foundMap := false
	for _, v := range analyzer.SortedRepeatValues(result.MapCounts) {
		count := result.MapCounts[v]
		if count > 1 {
			fmt.Printf("  %d — %d разів\n", v, count)
			foundMap = true
		}
	}
	if !foundMap {
		fmt.Println("  Повторів немає")
	}

	fmt.Printf("Результати алгоритмів збігаються: %t\n", result.Match)
}
