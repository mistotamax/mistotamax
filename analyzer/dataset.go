package analyzer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

const MaxDatasetSize = 1024 * 1024

type Dataset struct {
	SchemaVersion int    `json:"schema_version"`
	Variant       int    `json:"variant"`
	Subject       string `json:"subject"`
	Values        []int  `json:"values"`
	Unit          string `json:"unit"`
	Source        string `json:"source"`
	ObtainedAt    string `json:"obtained_at"`
	Seed          *int64 `json:"seed,omitempty"`
}

func (d Dataset) Validate() error {
	if d.SchemaVersion != 1 {
		return fmt.Errorf("непідтримувана версія схеми")
	}

	if d.Variant != 11 {
		return fmt.Errorf("неправильний варіант")
	}

	if strings.TrimSpace(d.Subject) == "" ||
		len([]rune(d.Subject)) > 100 {
		return fmt.Errorf("некоректна назва статті")
	}

	if d.Unit != "перегляди/добу" {
		return fmt.Errorf("неправильна одиниця вимірювання")
	}

	if d.Source != "generator" {
		return fmt.Errorf("невідоме походження даних")
	}

	if _, err := time.Parse(time.RFC3339, d.ObtainedAt); err != nil {
		return fmt.Errorf("некоректний час отримання даних")
	}

	_, err := NewAnalysisInput(d.Values)
	return err
}

func EncodeDataset(d Dataset) ([]byte, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}

	return json.MarshalIndent(d, "", "  ")
}

func LoadDataset(path string) (Dataset, error) {
	var d Dataset

	file, err := os.Open(path)
	if err != nil {
		return d, err
	}
	defer file.Close()

	data, err := io.ReadAll(
		io.LimitReader(file, MaxDatasetSize+1),
	)
	if err != nil {
		return d, err
	}

	if len(data) > MaxDatasetSize {
		return d, fmt.Errorf("файл перевищує 1 MiB")
	}
	var raw struct {
		Values []*int `json:"values"`
	}

	if err := json.Unmarshal(data, &raw); err != nil {
		return d, err
	}

	for _, value := range raw.Values {
		if value == nil {
			return d, fmt.Errorf("значення null заборонено")
		}
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&d); err != nil {
		return d, err
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return d, fmt.Errorf("очікується один JSON-документ")
	}

	if err := d.Validate(); err != nil {
		return d, err
	}

	return d, nil
}

func WriteNewFile(path string, data []byte) error {
	file, err := os.OpenFile(
		path,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0644,
	)
	if err != nil {
		return err
	}

	_, writeErr := file.Write(data)
	closeErr := file.Close()

	if writeErr != nil || closeErr != nil {
		removeErr := os.Remove(path)

		return fmt.Errorf(
			"помилка запису %s: запис=%v, закриття=%v, прибирання=%v",
			path, writeErr, closeErr, removeErr,
		)
	}

	return nil
}
