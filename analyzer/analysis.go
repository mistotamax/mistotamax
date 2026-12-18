package analyzer

import (
	"fmt"
	"reflect"
)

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

func Analyze(values []int) (AnalysisResult, error) {
	result := NewAnalysisResult()
	if len(values) < 5 || len(values) > 100 {
		return result, fmt.Errorf("кількість значень має бути від 5 до 100")
	}

	result.Count = len(values)
	result.Min = values[0]
	result.Max = values[0]

	for _, v := range values {
		if v < 0 || v > 1000000 {
			return AnalysisResult{}, fmt.Errorf("недопустиме значення: %d", v)
		}

		result.Sum += v

		if v < result.Min {
			result.Min = v
		}

		if v > result.Max {
			result.Max = v
		}

		switch {
		case v < 5000:
			result.Categories[0]++
		case v < 50000:
			result.Categories[1]++
		case v < 200000:
			result.Categories[2]++
		default:
			result.Categories[3]++
		}

		result.MapCounts[v]++
	}

	result.Average = float64(result.Sum) / float64(result.Count)

	for _, v := range values {
		if _, exists := result.NestedCounts[v]; exists {
			continue
		}

		count := 0

		for _, other := range values {
			if other == v {
				count++
			}
		}

		result.NestedCounts[v] = count
	}

	result.Match = result.AlgorithmsMatch()

	return result, nil
}
