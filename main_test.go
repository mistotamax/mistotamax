package main

import (
	"fmt"
	"testing"
)

func TestOfflineDoesNotCallGenerator(t *testing.T) {
	oldGenerate := generateValues
	oldSeeded := generateSeededValues

	defer func() {
		generateValues = oldGenerate
		generateSeededValues = oldSeeded
	}()

	calls := 0

	generateValues = func(count int, article string) ([]int, error) {
		calls++
		return nil, fmt.Errorf("генератор викликано")
	}

	generateSeededValues = func(count int, article string, seed int64) ([]int, error) {
		calls++
		return nil, fmt.Errorf("генератор викликано")
	}

	dataset, err := obtainDataset(
		"offline", "dataset.json", 0, "", nil, false,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(dataset.Values) != 5 {
		t.Fatal("неправильна кількість значень")
	}

	if calls != 0 {
		t.Fatal("offline викликав генератор")
	}

	t.Log("Offline: кількість викликів генератора =", calls)
}
