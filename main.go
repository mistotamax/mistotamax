package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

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
	fmt.Println("Варіант 11 — Перегляди Вікіпедії")
	fmt.Println("Показник: перегляди статті за добу; одиниця: перегляди/добу; діапазон: 0–1000000")
	for _, name := range categoryNames {
		fmt.Println("Категорія:", name)
	}
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Введіть кількість днів (5–100): ")
	countText, err := reader.ReadString('\n')
	if err != nil && len(countText) == 0 {
		fmt.Fprintln(os.Stderr, "Помилка читання кількості:", err)
		return
	}
	count, err := strconv.Atoi(strings.TrimSpace(countText))
	if err != nil {
		fmt.Fprintln(os.Stderr, "Помилка: кількість має бути цілим числом")
		return
	}
	if count < 5 || count > 100 {
		fmt.Fprintln(os.Stderr, "Помилка: кількість має бути від 5 до 100")
		return
	}
	fmt.Print("Введіть назву статті Вікіпедії: ")
	articleText, err := reader.ReadString('\n')
	if err != nil && len(articleText) == 0 {
		fmt.Fprintln(os.Stderr, "Помилка читання назви статті:", err)
		return
	}
	article := strings.TrimSpace(articleText)
	if article == "" {
		fmt.Fprintln(os.Stderr, "Помилка: назва статті не може бути порожньою")
		return
	}
	values, err := pageviews.Generate(count, article)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Помилка генератора:", err)
		return
	}
	if len(values) != count {
		fmt.Fprintf(os.Stderr, "Помилка: очікувалось %d значень, отримано %d\n", count, len(values))
		return
	}
	for i, v := range values {
		if v < 0 || v > 1000000 {
			fmt.Fprintf(os.Stderr, "Помилка: значення %d поза діапазоном (індекс %d)\n", v, i)
			return
		}
	}
	fmt.Printf("Стаття: %s\nДані (переглядів/добу): %v\n", article, values)
	result, err := Analyze(values)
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
