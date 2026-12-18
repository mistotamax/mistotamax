package analyzer

import (
	"html"
	"strings"
	"testing"
	"time"
)

func TestRenderReport(t *testing.T) {
	d := testDataset()

	result, err := Analyze(d.Values)
	if err != nil {
		t.Fatal(err)
	}

	reportTime := time.Date(
		2026, 12, 18, 15, 0, 0, 0, time.UTC,
	)

	data, err := RenderReport(d, result, "offline", reportTime)
	if err != nil {
		t.Fatal(err)
	}

	expected := []string{
		"Кібербезпека",
		"offline",
		"519800",
		"420000",
		"103960.00",
		"12500",
		"2026-12-18T15:00:00Z",
		d.ObtainedAt,
	}

	for _, value := range expected {
		if !strings.Contains(html.UnescapeString(string(data)), value) {
			t.Errorf("у звіті відсутнє: %s", value)
		}
	}
}

func TestReportEscaping(t *testing.T) {
	d := testDataset()
	d.Subject = `<b>Тест</b> & "дані"`

	result, err := Analyze(d.Values)
	if err != nil {
		t.Fatal(err)
	}

	data, err := RenderReport(d, result, "offline", time.Time{})
	if err != nil {
		t.Fatal(err)
	}

	html := string(data)

	if strings.Contains(html, "<b>Тест</b>") {
		t.Fatal("HTML-теги не екрановано")
	}

	if !strings.Contains(html, "&lt;b&gt;Тест&lt;/b&gt;") {
		t.Fatal("відсутній екранований текст")
	}
}

func TestReportNoRepeats(t *testing.T) {
	d := testDataset()
	d.Values = []int{100, 200, 300, 400, 500}
	d.Subject = strings.Repeat("А", 100)

	result, err := Analyze(d.Values)
	if err != nil {
		t.Fatal(err)
	}

	data, err := RenderReport(d, result, "offline", time.Time{})
	if err != nil {
		t.Fatal(err)
	}

	html := string(data)

	if !strings.Contains(html, "Повторів немає") {
		t.Fatal("відсутнє повідомлення про повтори")
	}

	if !strings.Contains(html, d.Subject) {
		t.Fatal("довга назва не відображається")
	}

	if !strings.Contains(html, "Пікова") {
		t.Fatal("відсутня категорія з нульовою кількістю")
	}
}
