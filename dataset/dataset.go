// Package dataset зберігає набір курсів у JSON і читає його назад.
// Пакет не обчислює статистику й не викликає os.Exit.
package dataset

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/MAksimyst/go-lab4/analyzer"
)

const (
	// SchemaVersion - версія формату JSON, яку розуміє завантажувач.
	SchemaVersion = 1
	// VariantNumber - номер мого варіанта.
	VariantNumber = 13
	// VariantName - назва варіанта.
	VariantName = "курси валют НБУ"
	// Unit - одиниця вимірювання значень.
	Unit = "UAH"

	// MaxInputBytes - межа читання: 1 MiB.
	MaxInputBytes = 1 << 20
	// MaxSubjectLength - максимальна довжина предметного параметра в символах.
	MaxSubjectLength = 100
)

// Dataset - один набір курсів зі службовими даними.
type Dataset struct {
	Subject     string
	Generator   string
	RetrievedAt time.Time
	Seed        *int64 // nil - seed не використовувався; 0 - seed явно дорівнює 0
	Values      []float64
}

// fileFormat - вигляд набору у JSON-файлі.
// Вказівники дають змогу відрізнити пропущене поле від нульового значення.
type fileFormat struct {
	SchemaVersion *int      `json:"schemaVersion"`
	Variant       *int      `json:"variant"`
	VariantName   string    `json:"variantName"`
	Subject       *string   `json:"subject"`
	Unit          string    `json:"unit"`
	Generator     *string   `json:"generator"`
	RetrievedAt   *string   `json:"retrievedAt"`
	Seed          *int64    `json:"seed,omitempty"`
	Count         *int      `json:"count,omitempty"`
	Values        []float64 `json:"values"`
}

// NormalizeSubject приводить код валюти до верхнього регістру та перевіряє його.
func NormalizeSubject(s string) (string, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if s == "" {
		return "", errors.New("порожній предметний параметр")
	}
	if utf8.RuneCountInString(s) > MaxSubjectLength {
		return "", fmt.Errorf("предметний параметр довший за %d символів", MaxSubjectLength)
	}
	return s, nil
}

// Validate перевіряє набір тими самими правилами, що й дані генератора.
func (d Dataset) Validate() error {
	if _, err := NormalizeSubject(d.Subject); err != nil {
		return err
	}
	if strings.TrimSpace(d.Generator) == "" {
		return errors.New("порожнє походження набору")
	}
	if d.RetrievedAt.IsZero() {
		return errors.New("не вказано час отримання набору")
	}
	for i, v := range d.Values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("значення №%d не є скінченним числом", i+1)
		}
	}
	// Кількість і діапазони перевіряє предметний пакет.
	_, err := analyzer.NewRateSeries(d.Subject, d.Values)
	return err
}

// Marshal перетворює набір на JSON (в пам'яті, файл не створюється).
func Marshal(d Dataset) ([]byte, error) {
	if err := d.Validate(); err != nil {
		return nil, fmt.Errorf("набір не можна зберегти: %w", err)
	}
	version, variant, subject, generator := SchemaVersion, VariantNumber, d.Subject, d.Generator
	retrieved := d.RetrievedAt.Format(time.RFC3339)
	count := len(d.Values)

	data, err := json.MarshalIndent(fileFormat{
		SchemaVersion: &version,
		Variant:       &variant,
		VariantName:   VariantName,
		Subject:       &subject,
		Unit:          Unit,
		Generator:     &generator,
		RetrievedAt:   &retrieved,
		Seed:          d.Seed,
		Count:         &count,
		Values:        d.Values,
	}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("кодування JSON: %w", err)
	}
	return append(data, '\n'), nil
}

// Read читає та перевіряє набір. Читається не більше MaxInputBytes байтів.
func Read(r io.Reader) (Dataset, error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxInputBytes+1))
	if err != nil {
		return Dataset{}, fmt.Errorf("читання даних: %w", err)
	}
	if len(raw) > MaxInputBytes {
		return Dataset{}, fmt.Errorf("файл перевищує %d байтів", MaxInputBytes)
	}
	return Unmarshal(raw)
}

// Unmarshal розбирає JSON та виконує перевірки після декодування.
func Unmarshal(raw []byte) (Dataset, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()

	var f fileFormat
	if err := decoder.Decode(&f); err != nil {
		return Dataset{}, fmt.Errorf("декодування JSON: %w", err)
	}
	// Після першого документа дозволені лише пробіли.
	var extra json.RawMessage
	if err := decoder.Decode(&extra); err != io.EOF {
		return Dataset{}, errors.New("після набору дозволено лише пробіли, а не другий документ чи текст")
	}

	if f.SchemaVersion == nil || f.Variant == nil || f.Subject == nil ||
		f.Generator == nil || f.RetrievedAt == nil || f.Values == nil {
		return Dataset{}, errors.New("відсутні обов'язкові поля (schemaVersion, variant, subject, generator, retrievedAt, values)")
	}
	if *f.SchemaVersion != SchemaVersion {
		return Dataset{}, fmt.Errorf("непідтримувана версія схеми: %d", *f.SchemaVersion)
	}
	if *f.Variant != VariantNumber {
		return Dataset{}, fmt.Errorf("набір іншого варіанта: %d", *f.Variant)
	}
	if f.Unit != Unit {
		return Dataset{}, fmt.Errorf("невідома одиниця вимірювання %q, очікували %q", f.Unit, Unit)
	}
	retrieved, err := time.Parse(time.RFC3339, *f.RetrievedAt)
	if err != nil {
		return Dataset{}, errors.New("час отримання має відповідати RFC 3339 із часовим поясом, наприклад 2026-12-18T12:00:00+02:00")
	}
	if f.Count != nil && *f.Count != len(f.Values) {
		return Dataset{}, fmt.Errorf("count=%d не збігається з кількістю значень %d", *f.Count, len(f.Values))
	}

	subject, err := NormalizeSubject(*f.Subject)
	if err != nil {
		return Dataset{}, err
	}
	d := Dataset{
		Subject:     subject,
		Generator:   *f.Generator,
		RetrievedAt: retrieved,
		Seed:        f.Seed,
		Values:      f.Values,
	}
	if err := d.Validate(); err != nil {
		return Dataset{}, err
	}
	return d, nil
}

// WriteNew створює новий файл із забороною заміни наявного (O_EXCL).
// Якщо запис не вдався, неповний файл прибирається.
func WriteNew(path string, content []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("створення %q: %w", path, err)
	}
	n, writeErr := f.Write(content)
	if writeErr == nil && n != len(content) {
		writeErr = io.ErrShortWrite
	}
	if err := errors.Join(writeErr, f.Close()); err != nil {
		cleanupErr := os.Remove(path)
		return fmt.Errorf("запис %q: %w", path, errors.Join(err, cleanupErr))
	}
	return nil
}
