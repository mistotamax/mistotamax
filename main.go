package main

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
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

func analyze(values []int) {
	if len(values) == 0 {
		fmt.Println("Немає даних для аналізу")
		return
	}
	sum, min, max := 0, values[0], values[0]
	categories := map[int]int{0: 0, 1: 0, 2: 0, 3: 0}
	frequencies := make(map[int]int)
	for _, v := range values {
		sum += v
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
		categories[category(v)]++
		frequencies[v]++
	}
	fmt.Printf("Кількість днів: %d\nСума переглядів: %d\nМінімум: %d\nМаксимум: %d\nСереднє: %.2f переглядів/добу\n", len(values), sum, min, max, float64(sum)/float64(len(values)))

	average := float64(sum) / float64(len(values))
	aboveCount := 0
	firstDay := 0

	for i, v := range values {
		if float64(v) > average {
			aboveCount++
			if firstDay == 0 {
				firstDay = i + 1
			}
		}
	}

	fmt.Printf("Днів вище середнього: %d\n", aboveCount)

	if aboveCount == 0 {
		fmt.Println("Днів вище середнього немає")
	} else {
		fmt.Printf("Перший день вище середнього: №%d\n", firstDay)
	}
	fmt.Println("Категорії:")
	for i, name := range categoryNames {
		fmt.Printf("  %s: %d\n", name, categories[i])
	}
	fmt.Println("Повтори (вкладені цикли):")
	foundNested := false
	nestedCounts := make(map[int]int)
	for i, v := range values {
		seen := false
		for j := 0; j < i; j++ {
			if values[j] == v {
				seen = true
				break
			}
		}
		if seen {
			continue
		}
		count := 0
		for _, other := range values {
			if other == v {
				count++
			}
		}
		nestedCounts[v] = count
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
	for i, v := range values {
		seen := false
		for j := 0; j < i; j++ {
			if values[j] == v {
				seen = true
				break
			}
		}
		if !seen && frequencies[v] > 1 {
			fmt.Printf("  %d — %d разів\n", v, frequencies[v])
			foundMap = true
		}
	}
	if !foundMap {
		fmt.Println("  Повторів немає")
	}
	fmt.Printf("Результати алгоритмів збігаються: %t\n", reflect.DeepEqual(nestedCounts, frequencies))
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
	analyze(values)
}
