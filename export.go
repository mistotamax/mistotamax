package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"wiki/analyzer"
)

type AboveAverageDay struct {
	Day   int `json:"day"`
	Views int `json:"views"`
}

type AboveAverageResult struct {
	Article string            `json:"article"`
	Average float64           `json:"average"`
	Days    []AboveAverageDay `json:"days"`
}

func runExportAboveAverage() {
	flags := flag.NewFlagSet("export-above-average", flag.ExitOnError)

	input := flags.String("input", "", "Вхідний JSON")
	output := flags.String("output", "", "Вихідний JSON")

	flags.Parse(os.Args[2:])

	if flags.NArg() > 0 {
		fail(2, "зайві аргументи")
	}

	if strings.TrimSpace(*input) == "" || strings.TrimSpace(*output) == "" {
		fail(2, "необхідно вказати --input та --output")
	}

	dataset, err := analyzer.LoadDataset(*input)
	if err != nil {
		fail(1, err.Error())
	}

	sum := 0
	for _, views := range dataset.Values {
		sum += views
	}

	average := float64(sum) / float64(len(dataset.Values))

	result := AboveAverageResult{
		Article: dataset.Subject,
		Average: average,
		Days:    make([]AboveAverageDay, 0),
	}

	for i, views := range dataset.Values {
		if float64(views) > average {
			result.Days = append(result.Days, AboveAverageDay{
				Day:   i + 1,
				Views: views,
			})
		}
	}

	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fail(1, err.Error())
	}

	if err := analyzer.WriteNewFile(*output, data); err != nil {
		fail(1, err.Error())
	}

	fmt.Println("JSON збережено:", *output)
}
