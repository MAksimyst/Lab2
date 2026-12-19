package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeSource - тестовий генератор із лічильником викликів.
type fakeSource struct {
	calls int
	fail  bool
}

func (f *fakeSource) generate(count int, subject string, seed *int64) ([]float64, error) {
	f.calls++
	if f.fail {
		return nil, errors.New("збій генератора")
	}
	base := []float64{30, 25, 30, 25, 40}
	out := make([]float64, count)
	for i := range out {
		out[i] = base[i%len(base)]
	}
	return out, nil
}

func (f *fakeSource) app() App {
	return App{
		Generate: f.generate,
		Name:     "test",
		Now:      func() time.Time { return time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC) },
	}
}

// exec запускає програму й повертає код, stdout і stderr.
func exec(t *testing.T, f *fakeSource, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut, f.app())
	return code, out.String(), errOut.String()
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// analysisPart повертає частину виводу з аналізом (без рядків про файли).
func analysisPart(out string) string {
	if i := strings.Index(out, "\nJSON збережено"); i >= 0 {
		out = out[:i]
	}
	if i := strings.Index(out, "\nHTML-звіт створено"); i >= 0 {
		out = out[:i]
	}
	return out
}

func TestOldOnlineCallWithoutMode(t *testing.T) {
	f := &fakeSource{}
	code, out, _ := exec(t, f, "--", "analyze", "--count", "5", "--subject", "usd", "--seed", "42")
	if code != exitOK || f.calls != 1 {
		t.Fatalf("код %d, викликів генератора %d", code, f.calls)
	}
	if !strings.Contains(out, "Currency: USD") || !strings.Contains(out, "--- REPEATS ---") {
		t.Errorf("несподіваний вивід:\n%s", out)
	}
}

func TestOnlineSaveThenOffline(t *testing.T) {
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "dataset.json")
	onlineHTML := filepath.Join(dir, "online.html")
	offlineHTML := filepath.Join(dir, "offline.html")

	f := &fakeSource{}
	code, onlineOut, errOut := exec(t, f, "analyze", "--mode", "online", "--count", "10",
		"--subject", "USD", "--seed", "0", "--save", jsonPath, "--report", onlineHTML)
	if code != exitOK {
		t.Fatalf("online: код %d, %s", code, errOut)
	}

	// "Новий процес": новий лічильник, генератор не повинен викликатися.
	g := &fakeSource{fail: true}
	code, offlineOut, errOut := exec(t, g, "analyze", "--mode", "offline", "--input", jsonPath, "--report", offlineHTML)
	if code != exitOK {
		t.Fatalf("offline: код %d, %s", code, errOut)
	}
	if g.calls != 0 {
		t.Fatalf("offline викликав генератор %d разів", g.calls)
	}
	if analysisPart(onlineOut) != analysisPart(offlineOut) {
		t.Errorf("результати аналізу різняться:\n%s\n---\n%s", onlineOut, offlineOut)
	}

	for _, p := range []string{onlineHTML, offlineHTML} {
		raw, err := os.ReadFile(p)
		if err != nil || !strings.Contains(string(raw), "USD") {
			t.Fatalf("звіт %s не створено: %v", p, err)
		}
	}
	raw, _ := os.ReadFile(offlineHTML)
	if !strings.Contains(string(raw), "offline") || !strings.Contains(string(raw), "2026-12-18T12:00:00Z") {
		t.Error("у звіті немає режиму або часу отримання набору")
	}
}

func TestOfflineDefaultInput(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	f := &fakeSource{}
	if code, _, e := exec(t, f, "analyze", "--count", "5", "--subject", "USD", "--save", "dataset.json"); code != 0 {
		t.Fatal(code, e)
	}
	g := &fakeSource{}
	if code, _, e := exec(t, g, "analyze", "--mode", "offline"); code != 0 || g.calls != 0 {
		t.Fatal(code, e, g.calls)
	}
}

func TestUsageErrors(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "out.json")
	cases := map[string][]string{
		"без команди":               {},
		"невідома команда":          {"foo"},
		"невідомий режим":           {"analyze", "--mode", "x", "--count", "5", "--subject", "USD"},
		"порожній режим":            {"analyze", "--mode", "", "--count", "5", "--subject", "USD"},
		"невідомий прапорець":       {"analyze", "--count", "5", "--subject", "USD", "--zzz"},
		"позиційний аргумент":       {"analyze", "--count", "5", "--subject", "USD", "extra"},
		"немає count":               {"analyze", "--subject", "USD"},
		"count 4":                   {"analyze", "--count", "4", "--subject", "USD"},
		"count 101":                 {"analyze", "--count", "101", "--subject", "USD"},
		"немає subject":             {"analyze", "--count", "5"},
		"порожній subject":          {"analyze", "--count", "5", "--subject", " "},
		"input в online":            {"analyze", "--count", "5", "--subject", "USD", "--input", "a.json"},
		"count в offline":           {"analyze", "--mode", "offline", "--count", "5"},
		"subject в offline":         {"analyze", "--mode", "offline", "--subject", "USD"},
		"seed в offline":            {"analyze", "--mode", "offline", "--seed", "1"},
		"save в offline":            {"analyze", "--mode", "offline", "--save", out},
		"порожній save":             {"analyze", "--count", "5", "--subject", "USD", "--save", ""},
		"порожній report":           {"analyze", "--count", "5", "--subject", "USD", "--report", " "},
		"порожній input":            {"analyze", "--mode", "offline", "--input", ""},
		"однакові save і report":    {"analyze", "--count", "5", "--subject", "USD", "--save", out, "--report", out},
		"input збігається з report": {"analyze", "--mode", "offline", "--input", out, "--report", out},
		"help з параметрами":        {"help", "x"},
		"version з параметрами":     {"version", "x"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			f := &fakeSource{}
			code, _, _ := exec(t, f, args...)
			if code != exitUsage {
				t.Fatalf("очікували код 2, отримали %d", code)
			}
			if f.calls != 0 || exists(out) {
				t.Error("генератор викликано або файл створено попри помилку CLI")
			}
		})
	}
}

func TestHelpAndVersion(t *testing.T) {
	f := &fakeSource{}
	for _, args := range [][]string{{"help"}, {"analyze", "-h"}, {"version"}} {
		if code, out, _ := exec(t, f, args...); code != exitOK || out == "" {
			t.Errorf("%v: код %d", args, code)
		}
	}
	_, out, _ := exec(t, f, "help")
	for _, want := range []string{"offline", "dataset.json", "не перезаписуються"} {
		if !strings.Contains(out, want) {
			t.Errorf("у довідці немає %q", want)
		}
	}
}

func TestOfflineFileErrors(t *testing.T) {
	dir := t.TempDir()
	broken := filepath.Join(dir, "broken.json")
	os.WriteFile(broken, []byte("{"), 0o600)

	for name, path := range map[string]string{
		"немає файла":   filepath.Join(dir, "none.json"),
		"каталог":       dir,
		"зламаний JSON": broken,
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeSource{}
			report := filepath.Join(t.TempDir(), "r.html")
			code, _, errOut := exec(t, f, "analyze", "--mode", "offline", "--input", path, "--report", report)
			if code != exitData || errOut == "" {
				t.Fatalf("очікували код 1 і повідомлення, отримали %d %q", code, errOut)
			}
			if f.calls != 0 || exists(report) {
				t.Error("генератор викликано або створено звіт")
			}
		})
	}
}

func TestExistingFilesAreNotOverwritten(t *testing.T) {
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "d.json")
	os.WriteFile(jsonPath, []byte("старе"), 0o600)

	f := &fakeSource{}
	code, _, _ := exec(t, f, "analyze", "--count", "5", "--subject", "USD", "--save", jsonPath)
	if code != exitData {
		t.Fatalf("очікували код 1, отримали %d", code)
	}
	if raw, _ := os.ReadFile(jsonPath); string(raw) != "старе" {
		t.Fatalf("файл змінено: %q", raw)
	}

	// Те саме для HTML.
	htmlPath := filepath.Join(dir, "r.html")
	os.WriteFile(htmlPath, []byte("старий звіт"), 0o600)
	code, _, _ = exec(t, f, "analyze", "--count", "5", "--subject", "USD", "--report", htmlPath)
	if code != exitData {
		t.Fatalf("очікували код 1, отримали %d", code)
	}
	if raw, _ := os.ReadFile(htmlPath); string(raw) != "старий звіт" {
		t.Fatalf("звіт змінено: %q", raw)
	}
}

func TestMissingParentDirectory(t *testing.T) {
	report := filepath.Join(t.TempDir(), "немає", "r.html")
	f := &fakeSource{}
	code, out, errOut := exec(t, f, "analyze", "--count", "5", "--subject", "USD", "--report", report)
	if code != exitData || errOut == "" {
		t.Fatalf("код %d, stderr %q", code, errOut)
	}
	if strings.Contains(out, "HTML-звіт створено") {
		t.Error("повідомлено про успіх попри помилку")
	}
}

func TestJSONSavedButHTMLFailed(t *testing.T) {
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "d.json")
	report := filepath.Join(dir, "немає", "r.html")
	f := &fakeSource{}
	code, out, errOut := exec(t, f, "analyze", "--count", "5", "--subject", "USD", "--save", jsonPath, "--report", report)
	if code != exitData {
		t.Fatalf("очікували код 1, отримали %d", code)
	}
	if !exists(jsonPath) {
		t.Fatal("JSON має бути створений першим")
	}
	if !strings.Contains(errOut, "d.json") || !strings.Contains(errOut, "уже створено") {
		t.Errorf("у stderr немає повідомлення про створений JSON: %q", errOut)
	}
	if strings.Contains(out, "HTML-звіт створено") {
		t.Error("повідомлено про повний успіх")
	}
}

func TestGeneratorFailure(t *testing.T) {
	f := &fakeSource{fail: true}
	save := filepath.Join(t.TempDir(), "d.json")
	code, _, _ := exec(t, f, "analyze", "--count", "5", "--subject", "USD", "--save", save)
	if code != exitData || exists(save) {
		t.Fatalf("код %d, файл існує: %v", code, exists(save))
	}
}
