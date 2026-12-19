package analyzer

import (
	"reflect"
	"testing"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/pageviews"
)

func TestAnalyze(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		want   AnalysisResult
	}{
		{
			name:   "Mixed values with duplicates",
			values: []int{800, 12500, 12500, 74000, 420000},
			want: AnalysisResult{
				Count:      5,
				Sum:        519800,
				Min:        800,
				Max:        420000,
				Average:    103960,
				Categories: [4]int{1, 2, 1, 1},
				NestedCounts: map[int]int{
					800: 1, 12500: 2, 74000: 1, 420000: 1,
				},
				MapCounts: map[int]int{
					800: 1, 12500: 2, 74000: 1, 420000: 1,
				},
				Match: true,
			},
		},
		{
			name:   "All values equal",
			values: []int{5000, 5000, 5000, 5000, 5000},
			want: AnalysisResult{
				Count:        5,
				Sum:          25000,
				Min:          5000,
				Max:          5000,
				Average:      5000,
				Categories:   [4]int{0, 5, 0, 0},
				NestedCounts: map[int]int{5000: 5},
				MapCounts:    map[int]int{5000: 5},
				Match:        true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Analyze(tt.values)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestAnalyzeInvalid(t *testing.T) {
	tests := []struct {
		name   string
		values []int
	}{
		{"Empty data", []int{}},
		{"Too few values", []int{1, 2, 3, 4}},
		{"Too many values", make([]int, 101)},
		{"Negative value", []int{1, 2, 3, 4, -1}},
		{"Value above limit", []int{1, 2, 3, 4, 1000001}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Analyze(tt.values)
			if err == nil {
				t.Error("Expected an error")
			}
		})
	}
}

func TestAnalyzeBoundaries(t *testing.T) {
	values := []int{
		0, 4999, 5000, 49999,
		50000, 199999, 200000, 1000000,
	}

	result, err := Analyze(values)
	if err != nil {
		t.Fatal(err)
	}

	want := [4]int{2, 2, 2, 2}

	if result.Categories != want {
		t.Errorf("Got %v, want %v", result.Categories, want)
	}
}
func TestGeneratorWithSeed(t *testing.T) {
	first, err := pageviews.GenerateWithSeed(5, "Кібербезпека", 42)
	if err != nil {
		t.Fatal(err)
	}

	second, err := pageviews.GenerateWithSeed(5, "Кібербезпека", 42)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(first, second) {
		t.Fatal("Same seed produced different values")
	}

	result, err := Analyze(first)
	if err != nil {
		t.Fatal(err)
	}

	if result.Count != 5 || !result.Match {
		t.Errorf("Unexpected analysis result: %+v", result)
	}
}
func TestSortedRepeatValues(t *testing.T) {
	counts := map[int]int{
		74000: 2,
		800:   3,
		12500: 2,
		5000:  1,
	}

	want := []int{800, 12500, 74000}
	got := SortedRepeatValues(counts)

	if !reflect.DeepEqual(got, want) {
		t.Errorf("отримано %v, очікувалось %v", got, want)
	}
}

func TestViewsAt(t *testing.T) {
	input, err := NewAnalysisInput([]int{100, 100, 0, 500, 800})
	if err != nil {
		t.Fatal(err)
	}

	views, err := input.ViewsAt(1)
	if err != nil || views != 100 {
		t.Fatalf("Expected 100, got %d, error: %v", views, err)
	}

	for _, index := range []int{-1, 5} {
		if _, err := input.ViewsAt(index); err == nil {
			t.Errorf("Expected error for index %d", index)
		}
	}
}
