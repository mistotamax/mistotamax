package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"wiki/analyzer"
)

func TestExportAboveAverage(t *testing.T) {
	tests := []struct {
		name    string
		values  []int
		average float64
		days    []AboveAverageDay
	}{
		{
			"AboveAverage",
			[]int{100, 100, 0, 500, 800},
			300,
			[]AboveAverageDay{{Day: 4, Views: 500}, {Day: 5, Views: 800}},
		},
		{
			"EqualValues",
			[]int{100, 100, 100, 100, 100},
			100,
			[]AboveAverageDay{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			input := filepath.Join(dir, "dataset.json")
			output := filepath.Join(dir, "above-average.json")

			dataset := analyzer.Dataset{
				SchemaVersion: 1,
				Variant:       11,
				Subject:       "Wiki",
				Values:        tt.values,
				Unit:          "перегляди/добу",
				Source:        "generator",
				ObtainedAt:    "2026-12-21T12:00:00Z",
			}

			data, err := analyzer.EncodeDataset(dataset)
			if err != nil {
				t.Fatal(err)
			}

			if err := analyzer.WriteNewFile(input, data); err != nil {
				t.Fatal(err)
			}

			cmd := exec.Command("go", "run", ".", "export-above-average", "--input", input, "--output", output)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, out)
			}

			data, err = os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}

			var result AboveAverageResult
			if err := json.Unmarshal(data, &result); err != nil {
				t.Fatal(err)
			}

			if result.Article != dataset.Subject ||
				result.Average != tt.average ||
				!reflect.DeepEqual(result.Days, tt.days) {
				t.Fatalf("Unexpected result: %+v", result)
			}
		})
	}
}
