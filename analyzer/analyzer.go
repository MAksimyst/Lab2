// Package analyzer аналізує набір курсів валюти.
package analyzer

import (
	"errors"
	"fmt"
	"strings"
)

const (
	MinCount = 5
	MaxCount = 100

	minRate = 20
	maxRate = 80
)

// Rate - курс валюти в гривнях.
type Rate float64

// Category повертає категорію курсу.
func (r Rate) Category() string {
	switch {
	case r <= 29.99:
		return "Low"
	case r < 40:
		return "Moderate"
	case r < 55:
		return "High"
	default:
		return "Very high"
	}
}

// RateSeries - перевірений набір курсів однієї валюти.
type RateSeries struct {
	currency string
	rates    []Rate
}

// CategoryCount - кількість значень в одній категорії.
type CategoryCount struct {
	Name  string
	Count int
}

// Repeat - значення, яке трапилося кілька разів.
type Repeat struct {
	Value Rate
	Count int
}

// Report - результат аналізу.
type Report struct {
	Count      int
	Sum        float64
	Min        float64
	Max        float64
	Average    float64
	Categories []CategoryCount
	Repeats    []Repeat
}

// NewRateSeries перевіряє дані та копіює їх у новий набір.
func NewRateSeries(currency string, values []float64) (RateSeries, error) {
	if strings.TrimSpace(currency) == "" {
		return RateSeries{}, errors.New("порожній код валюти")
	}
	if len(values) < MinCount || len(values) > MaxCount {
		return RateSeries{}, fmt.Errorf("кількість значень має бути від %d до %d", MinCount, MaxCount)
	}

	rates := make([]Rate, len(values))
	for i, v := range values {
		// Така умова відхиляє також NaN.
		if !(v >= minRate && v <= maxRate) {
			return RateSeries{}, fmt.Errorf("значення %v поза діапазоном %d-%d", v, minRate, maxRate)
		}
		rates[i] = Rate(v)
	}

	return RateSeries{currency: currency, rates: rates}, nil
}

// Analyze повертає повний результат аналізу.
// Набір має бути створений через NewRateSeries.
func (s RateSeries) Analyze() Report {
	report := s.statistics()
	report.Categories = s.categories()
	report.Repeats = s.repeats()
	return report
}

func (s RateSeries) statistics() Report {
	sum := 0.0
	lowest := s.rates[0]
	highest := s.rates[0]

	for _, r := range s.rates {
		sum += float64(r)
		lowest = min(lowest, r)
		highest = max(highest, r)
	}

	return Report{
		Count:   len(s.rates),
		Sum:     sum,
		Min:     float64(lowest),
		Max:     float64(highest),
		Average: sum / float64(len(s.rates)),
	}
}

func (s RateSeries) categories() []CategoryCount {
	result := []CategoryCount{
		{Name: "Low"},
		{Name: "Moderate"},
		{Name: "High"},
		{Name: "Very high"},
	}

	for _, r := range s.rates {
		for i := range result {
			if result[i].Name == r.Category() {
				result[i].Count++
			}
		}
	}

	return result
}

// repeats зберігає порядок першої появи значень.
func (s RateSeries) repeats() []Repeat {
	counts := map[Rate]int{}
	for _, r := range s.rates {
		counts[r]++
	}

	var result []Repeat
	for _, r := range s.rates {
		if counts[r] > 1 {
			result = append(result, Repeat{Value: r, Count: counts[r]})
			delete(counts, r) // щоб не додати значення двічі
		}
	}

	return result
}
