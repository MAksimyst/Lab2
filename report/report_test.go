package report

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/MAksimyst/go-lab4/analyzer"
	"github.com/MAksimyst/go-lab4/dataset"
)

var now = time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)

func build(t *testing.T, subject string, values []float64) View {
	t.Helper()
	d := dataset.Dataset{
		Subject:     subject,
		Generator:   "test",
		RetrievedAt: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC),
		Values:      values,
	}
	series, err := analyzer.NewRateSeries(d.Subject, d.Values)
	if err != nil {
		t.Fatal(err)
	}
	return BuildView(d, series.Analyze(), "offline", now)
}

func TestRenderContent(t *testing.T) {
	html, err := Render(build(t, "USD", []float64{30, 25, 30, 25, 40}))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`lang="uk"`, "USD", "offline",
		"2026-12-01T09:00:00Z", // час отримання
		"2026-12-18T12:00:00Z", // час створення
		"150.00",               // сума
		"Low", "Moderate", "High", "Very high",
		"<td class=\"number\">30</td><td class=\"number\">2</td>", // повтор
	} {
		if !bytes.Contains(html, []byte(want)) {
			t.Errorf("у HTML немає %q", want)
		}
	}
	if bytes.Contains(html, []byte("Повторів немає")) {
		t.Error("повтори є, а звіт каже, що їх немає")
	}
}

func TestNoRepeatsAndZeroCategory(t *testing.T) {
	html, err := Render(build(t, "USD", []float64{25, 30, 40, 55, 60}))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(html, []byte("Повторів немає")) {
		t.Error("очікували повідомлення про відсутність повторів")
	}
	html, _ = Render(build(t, "USD", []float64{30, 30, 30, 30, 30}))
	if !bytes.Contains(html, []byte(`<td>Very high</td><td class="number">0</td>`)) {
		t.Error("нульова категорія має бути у звіті")
	}
}

func TestEscaping(t *testing.T) {
	for _, subject := range []string{
		`<script>document.title='НЕБЕЗПЕЧНО'</script>`,
		`<b>Тест</b> & "дані"`,
	} {
		v := build(t, subject, []float64{30, 30, 30, 30, 30})
		html, err := Render(v)
		if err != nil {
			t.Fatal(err)
		}
		// BuildView робить subject верхнім регістром лише в CLI, тому тут беремо як є.
		if bytes.Contains(html, []byte(subject)) {
			t.Errorf("текст %q не екрановано", subject)
		}
		if bytes.Contains(html, []byte("<b>Тест</b>")) || strings.Count(string(html), "<script>") != 1 {
			t.Error("предметний текст став розміткою (у шаблоні має бути лише один власний <script>)")
		}
	}
}

func TestBrokenTemplate(t *testing.T) {
	v := build(t, "USD", []float64{30, 30, 30, 30, 30})
	for _, src := range []string{"{{", "{{.UnknownField}}"} {
		if _, err := RenderTemplate(src, v); err == nil {
			t.Errorf("шаблон %q має давати помилку", src)
		}
	}
}

func TestRenderTo(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderTo(&buf, build(t, "EUR", []float64{30, 31, 32, 33, 34})); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "EUR") {
		t.Error("немає предметного параметра")
	}
}

func TestSeedDisplay(t *testing.T) {
	v := build(t, "USD", []float64{30, 30, 30, 30, 30})
	if v.Seed != "не використовувався" {
		t.Errorf("seed: %q", v.Seed)
	}
}
