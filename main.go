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

func category(v int) int {
	switch {
	case v < 5000:
		return 0
	case v < 50000:
		return 1
	case v < 200000:
		return 2
	default:
		return 3
	}
}

func main() {
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(1)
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
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Println("Доступні команди:")
	fmt.Println("  analyze --count 5 --subject \"Кібербезпека\" --seed 42")
	fmt.Println("  help")
	fmt.Println("  version")
}

func runAnalyze() {
	fmt.Println("Варіант 11 — Перегляди Вікіпедії")
	fmt.Println("Показник: перегляди статті за добу; одиниця: перегляди/добу; діапазон: 0–1000000")
	for _, name := range categoryNames {
		fmt.Println("Категорія:", name)
	}
	count := flag.Int("count", 0, "Кількість днів")
	subject := flag.String("subject", "", "Назва статті")
	seed := flag.Int64("seed", 0, "Початкове значення генератора")
	flag.CommandLine.Parse(os.Args[2:])

	if *count < 5 || *count > 100 {
		fmt.Fprintln(os.Stderr, "Помилка: кількість має бути від 5 до 100")
		os.Exit(1)
	}

	article := strings.TrimSpace(*subject)
	if article == "" {
		fmt.Fprintln(os.Stderr, "Помилка: назва статті не може бути порожньою")
		os.Exit(1)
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
		return
	}
	if len(values) != *count {
		fmt.Fprintf(os.Stderr, "Помилка: очікувалось %d значень, отримано %d\n", *count, len(values))
		return
	}
	for i, v := range values {
		if v < 0 || v > 1000000 {
			fmt.Fprintf(os.Stderr, "Помилка: значення %d поза діапазоном (індекс %d)\n", v, i)
			return
		}
	}
	fmt.Printf("Стаття: %s\nДані (переглядів/добу): %v\n", article, values)
	result, err := analyzer.Analyze(values)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Помилка аналізу:", err)
		return
	}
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
	foundNested := false
	for v, count := range result.NestedCounts {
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
	for v, count := range result.MapCounts {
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
