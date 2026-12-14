package analyzer

import (
	"reflect"
	"testing"
)

func categories(low, moderate, high, veryHigh int) []CategoryCount {
	return []CategoryCount{
		{"Low", low},
		{"Moderate", moderate},
		{"High", high},
		{"Very high", veryHigh},
	}
}

func TestAnalyze(t *testing.T) {
	tests := []struct {
		name   string
		values []float64
		want   Report
	}{
		{
			name:   "без повторів",
			values: []float64{25, 30, 40, 55, 60},
			want: Report{
				Count: 5, Sum: 210, Min: 25, Max: 60, Average: 42,
				Categories: categories(1, 1, 1, 2),
			},
		},
		{
			name:   "з повторами",
			values: []float64{30, 25, 30, 25, 40},
			want: Report{
				Count: 5, Sum: 150, Min: 25, Max: 40, Average: 30,
				Categories: categories(2, 2, 1, 0),
				Repeats:    []Repeat{{30, 2}, {25, 2}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			series, err := NewRateSeries("USD", tt.values)
			if err != nil {
				t.Fatalf("очікували без помилки, отримали %v", err)
			}
			got := series.Analyze()
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("очікували %+v, отримали %+v", tt.want, got)
			}
		})
	}
}

func TestCategory(t *testing.T) {
	tests := []struct {
		value Rate
		want  string
	}{
		{20, "Low"},
		{29.99, "Low"},
		{30, "Moderate"},
		{39.99, "Moderate"},
		{40, "High"},
		{54.99, "High"},
		{55, "Very high"},
		{80, "Very high"},
	}

	for _, tt := range tests {
		if got := tt.value.Category(); got != tt.want {
			t.Errorf("Category(%v): очікували %s, отримали %s", tt.value, tt.want, got)
		}
	}
}

func TestNewRateSeriesErrors(t *testing.T) {
	tests := []struct {
		name     string
		currency string
		values   []float64
	}{
		{"порожня валюта", " ", []float64{30, 30, 30, 30, 30}},
		{"порожній набір", "USD", nil},
		{"замало значень", "USD", []float64{30, 30, 30, 30}},
		{"забагато значень", "USD", make([]float64, 101)},
		{"нижче діапазону", "USD", []float64{19.99, 30, 30, 30, 30}},
		{"вище діапазону", "USD", []float64{80.01, 30, 30, 30, 30}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewRateSeries(tt.currency, tt.values); err == nil {
				t.Error("очікували помилку, отримали nil")
			}
		})
	}
}
