package analyzer

import (
	"fmt"
	"reflect"
	"sort"
)

type AnalysisInput struct {
	values []int
}

func NewAnalysisInput(values []int) (AnalysisInput, error) {
	if len(values) < 5 || len(values) > 100 {
		return AnalysisInput{}, fmt.Errorf("кількість значень має бути від 5 до 100")
	}

	for _, v := range values {
		if v < 0 || v > 1000000 {
			return AnalysisInput{}, fmt.Errorf("недопустиме значення: %d", v)
		}
	}

	return AnalysisInput{
		values: append([]int(nil), values...),
	}, nil
}

type AnalysisResult struct {
	Count        int
	Sum          int
	Min          int
	Max          int
	Average      float64
	Categories   [4]int
	NestedCounts map[int]int
	MapCounts    map[int]int
	Match        bool
}

func NewAnalysisResult() AnalysisResult {
	return AnalysisResult{
		NestedCounts: make(map[int]int),
		MapCounts:    make(map[int]int),
	}
}

func (r AnalysisResult) AlgorithmsMatch() bool {
	return reflect.DeepEqual(r.NestedCounts, r.MapCounts)
}

func calculateCategories(values []int) [4]int {
	var categories [4]int

	for _, v := range values {
		switch {
		case v < 5000:
			categories[0]++
		case v < 50000:
			categories[1]++
		case v < 200000:
			categories[2]++
		default:
			categories[3]++
		}
	}

	return categories
}

func calculateStatistics(values []int, result *AnalysisResult) {
	result.Count = len(values)
	result.Min = values[0]
	result.Max = values[0]

	for _, v := range values {
		result.Sum += v

		if v < result.Min {
			result.Min = v
		}

		if v > result.Max {
			result.Max = v
		}
	}

	result.Average = float64(result.Sum) / float64(result.Count)
}

func countNested(values []int) map[int]int {
	counts := make(map[int]int)

	for _, v := range values {
		if _, exists := counts[v]; exists {
			continue
		}

		count := 0
		for _, other := range values {
			if other == v {
				count++
			}
		}

		counts[v] = count
	}

	return counts
}

func countMap(values []int) map[int]int {
	counts := make(map[int]int)

	for _, v := range values {
		counts[v]++
	}

	return counts
}

func Analyze(values []int) (AnalysisResult, error) {
	input, err := NewAnalysisInput(values)
	if err != nil {
		return AnalysisResult{}, err
	}

	values = input.values
	result := NewAnalysisResult()

	calculateStatistics(values, &result)
	result.Categories = calculateCategories(values)
	result.NestedCounts = countNested(values)
	result.MapCounts = countMap(values)
	result.Match = result.AlgorithmsMatch()

	return result, nil
}
func SortedRepeatValues(counts map[int]int) []int {
	var values []int

	for value, count := range counts {
		if count > 1 {
			values = append(values, value)
		}
	}

	sort.Ints(values)
	return values
}
func (input AnalysisInput) ViewsAt(index int) (int, error) {
	if index < 0 || index >= len(input.values) {
		return 0, fmt.Errorf("індекс дня поза діапазоном")
	}
	return input.values[index], nil
}
