package analyzer

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func testDataset() Dataset {
	seed := int64(42)

	return Dataset{
		SchemaVersion: 1,
		Variant:       11,
		Subject:       "Кібербезпека",
		Values:        []int{420000, 12500, 800, 12500, 74000},
		Unit:          "перегляди/добу",
		Source:        "generator",
		ObtainedAt:    "2026-12-18T12:00:00+02:00",
		Seed:          &seed,
	}
}

func TestDatasetRoundTrip(t *testing.T) {
	original := testDataset()
	path := filepath.Join(t.TempDir(), "dataset.json")

	data, err := EncodeDataset(original)
	if err != nil {
		t.Fatal(err)
	}

	if err := WriteNewFile(path, data); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadDataset(path)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(original, loaded) {
		t.Fatal("дані після читання змінилися")
	}

	first, err := Analyze(original.Values)
	if err != nil {
		t.Fatal(err)
	}

	second, err := Analyze(loaded.Values)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(first, second) {
		t.Fatal("результати аналізу відрізняються")
	}
}

func TestInvalidJSON(t *testing.T) {
	valid, err := EncodeDataset(testDataset())
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		data string
	}{
		{"empty", ""},
		{"broken", "{"},
		{"second_document", string(valid) + "{}"},
		{"unknown_field", `{"unknown":123}`},
		{"wrong_schema", strings.Replace(
			string(valid), `"schema_version": 1`,
			`"schema_version": 2`, 1)},
		{"wrong_variant", strings.Replace(
			string(valid), `"variant": 11`,
			`"variant": 12`, 1)},
		{"wrong_time", strings.Replace(
			string(valid), "2026-12-18T12:00:00+02:00",
			"invalid", 1)},
		{"null_value", strings.Replace(
			string(valid), "420000", "null", 1)},
		{"wrong_type", strings.Replace(
			string(valid), "420000", `"text"`, 1)},
		{"out_of_range", strings.Replace(
			string(valid), "420000", "1000001", 1)},
		{"too_large", strings.Repeat(" ", MaxDatasetSize+1)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "invalid.json")

			if err := os.WriteFile(path,
				[]byte(tt.data), 0644); err != nil {
				t.Fatal(err)
			}

			if _, err := LoadDataset(path); err == nil {
				t.Fatal("некоректний JSON прийнято")
			}
		})
	}
}

func TestNoOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file.json")

	if err := WriteNewFile(path, []byte("original")); err != nil {
		t.Fatal(err)
	}

	if err := WriteNewFile(path, []byte("changed")); err == nil {
		t.Fatal("перезапис дозволено")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "original" {
		t.Fatal("наявний файл змінено")
	}
}
