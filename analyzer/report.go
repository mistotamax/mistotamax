package analyzer

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"time"
)

//go:embed report.html
var reportTemplate string

type CategoryRow struct {
	Name  string
	Count int
}

type RepeatRow struct {
	Value int
	Count int
}

type ValueRow struct {
	Day   int
	Value int
}

type ReportData struct {
	Dataset    Dataset
	Result     AnalysisResult
	Mode       string
	ReportTime string
	SeedText   string
	Categories []CategoryRow
	Repeats    []RepeatRow
	Rows       []ValueRow
}

func RenderReport(d Dataset, result AnalysisResult,
	mode string, reportTime time.Time) ([]byte, error) {

	data := ReportData{
		Dataset:    d,
		Result:     result,
		Mode:       mode,
		ReportTime: reportTime.Format(time.RFC3339),
		SeedText:   "Не задано",
	}

	if d.Seed != nil {
		data.SeedText = fmt.Sprint(*d.Seed)
	}

	names := []string{
		"Низька увага (0–4999)",
		"Звичайна (5000–49999)",
		"Висока (50000–199999)",
		"Пікова (200000–1000000)",
	}

	for i, name := range names {
		data.Categories = append(data.Categories,
			CategoryRow{
				Name:  name,
				Count: result.Categories[i],
			})
	}

	for _, value := range SortedRepeatValues(result.MapCounts) {
		data.Repeats = append(data.Repeats,
			RepeatRow{
				Value: value,
				Count: result.MapCounts[value],
			})
	}

	for i, value := range d.Values {
		data.Rows = append(data.Rows,
			ValueRow{
				Day:   i + 1,
				Value: value,
			})
	}

	tmpl, err := template.New("report").Parse(reportTemplate)
	if err != nil {
		return nil, err
	}

	var buffer bytes.Buffer

	if err := tmpl.Execute(&buffer, data); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}
