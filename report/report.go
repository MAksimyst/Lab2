// Package report формує самодостатній HTML-звіт за результатом аналізу.
package report

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"time"

	"github.com/MAksimyst/go-lab4/analyzer"
	"github.com/MAksimyst/go-lab4/dataset"
)

//go:embed report.tmpl.html
var templateSource string

// ValueRow - один рядок таблиці вихідних значень.
type ValueRow struct {
	Position int
	Value    string
	Category string
}

// CategoryRow - рядок таблиці категорій.
type CategoryRow struct {
	Name  string
	Count int
}

// RepeatRow - рядок таблиці повторів.
type RepeatRow struct {
	Value string
	Count int
}

// View - модель представлення: усе вже пораховано, шаблон лише показує.
type View struct {
	Title         string
	VariantNumber int
	VariantName   string
	Subject       string
	Unit          string
	Generator     string
	Mode          string
	Seed          string
	RetrievedAt   string
	GeneratedAt   string
	Count         int
	Sum           string
	Min           string
	Max           string
	Average       string
	Values        []ValueRow
	Categories    []CategoryRow
	Repeats       []RepeatRow
}

// BuildView готує модель представлення. Час формування звіту передається
// параметром, тому тести не залежать від годинника.
func BuildView(d dataset.Dataset, result analyzer.Report, mode string, now time.Time) View {
	v := View{
		Title:         "Звіт з аналізу курсів валюти " + d.Subject,
		VariantNumber: dataset.VariantNumber,
		VariantName:   dataset.VariantName,
		Subject:       d.Subject,
		Unit:          dataset.Unit,
		Generator:     d.Generator,
		Mode:          mode,
		Seed:          "не використовувався",
		RetrievedAt:   d.RetrievedAt.Format(time.RFC3339),
		GeneratedAt:   now.Format(time.RFC3339),
		Count:         result.Count,
		Sum:           fmt.Sprintf("%.2f", result.Sum),
		Min:           fmt.Sprintf("%.2f", result.Min),
		Max:           fmt.Sprintf("%.2f", result.Max),
		Average:       fmt.Sprintf("%.2f", result.Average),
	}
	if d.Seed != nil {
		v.Seed = fmt.Sprint(*d.Seed)
	}
	for i, value := range d.Values {
		v.Values = append(v.Values, ValueRow{
			Position: i + 1,
			Value:    fmt.Sprintf("%.2f", value),
			Category: analyzer.Rate(value).Category(),
		})
	}
	for _, c := range result.Categories {
		v.Categories = append(v.Categories, CategoryRow{Name: c.Name, Count: c.Count})
	}
	for _, r := range result.Repeats {
		// Без округлення, як і в консольному виводі.
		v.Repeats = append(v.Repeats, RepeatRow{Value: fmt.Sprintf("%v", r.Value), Count: r.Count})
	}
	return v
}

// Render виконує шаблон у буфері й повертає готовий HTML.
// Файл тут не створюється: помилка шаблону не залишить половину документа.
func Render(v View) ([]byte, error) {
	return RenderTemplate(templateSource, v)
}

// RenderTemplate виконує довільний (довірений) шаблон; використовується в тестах.
func RenderTemplate(source string, v View) ([]byte, error) {
	tmpl, err := template.New("report").Option("missingkey=error").Parse(source)
	if err != nil {
		return nil, fmt.Errorf("розбір шаблону: %w", err)
	}
	var out bytes.Buffer
	if err := tmpl.Execute(&out, v); err != nil {
		return nil, fmt.Errorf("виконання шаблону: %w", err)
	}
	return out.Bytes(), nil
}

// RenderTo записує HTML у будь-який io.Writer.
func RenderTo(w io.Writer, v View) error {
	data, err := Render(v)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}
