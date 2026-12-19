package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/MAksimyst/go-lab4/analyzer"
	"github.com/MAksimyst/go-lab4/dataset"
	"github.com/MAksimyst/go-lab4/report"
)

const (
	appName = "Аналізатор курсів валют"
	variant = "Варіант № 13: курси валют НБУ"
	version = "4.0.0"

	defaultInput = "dataset.json"

	exitOK    = 0
	exitData  = 1
	exitUsage = 2
)

const usage = `Команди:
  analyze [--mode online] --count N --subject КОД [--seed N] [--save PATH] [--report PATH]
  analyze --mode offline [--input PATH] [--report PATH]
  export-metadata --input PATH --output PATH
  help
  version

Прапорці analyze:
  --mode     online (типово) або offline
  --count    кількість значень, від 5 до 100 (лише online, обов'язковий)
  --subject  код валюти, наприклад USD (лише online, обов'язковий)
  --seed     число для відтворюваної генерації (лише online, необов'язковий)
  --save     шлях НОВОГО JSON-файла для збереження набору (лише online)
  --input    JSON-файл для аналізу (лише offline, типово dataset.json
             у поточному робочому каталозі)
  --report   шлях НОВОГО HTML-звіту (online і offline)

Наявні файли не перезаписуються: для повторного запуску вкажіть нове ім'я.
Батьківські каталоги автоматично не створюються.
У режимі offline генератор не викликається.
`

// Generator повертає значення курсів. seed == nil означає "без seed".
type Generator func(count int, subject string, seed *int64) ([]float64, error)

// App містить залежності, які підміняються в тестах.
type App struct {
	Generate Generator
	Name     string // назва генератора, що записується в JSON
	Now      func() time.Time
}

// options - перевірені параметри команди analyze.
type options struct {
	mode    string
	count   int
	subject string
	seed    *int64
	save    string
	input   string
	report  string
}

// run обирає підкоманду та повертає код завершення.
func run(args []string, stdout, stderr io.Writer, app App) int {
	// go run . -- ... передає програмі й сам роздільник "--".
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		return usageError(stderr, "не вказано команду")
	}

	switch args[0] {
	case "analyze":
		return runAnalyze(args[1:], stdout, stderr, app)
	case "export-metadata":
		return runExportMetadata(args[1:], stdout, stderr)
	case "help":
		if len(args) > 1 {
			return usageError(stderr, "help не приймає параметрів")
		}
		printHelp(stdout)
		return exitOK
	case "version":
		if len(args) > 1 {
			return usageError(stderr, "version не приймає параметрів")
		}
		fmt.Fprintln(stdout, appName, version)
		return exitOK
	default:
		return usageError(stderr, "невідома команда: "+args[0])
	}
}

// parseAnalyze розбирає прапорці й перевіряє сумісність. Файли тут не чіпаються.
func parseAnalyze(args []string) (opts options, help bool, err error) {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // повідомлення виводимо самі
	mode := fs.String("mode", "online", "")
	count := fs.Int("count", 0, "")
	subject := fs.String("subject", "", "")
	seed := fs.Int64("seed", 0, "")
	save := fs.String("save", "", "")
	input := fs.String("input", "", "")
	reportPath := fs.String("report", "", "")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return options{}, true, nil
		}
		return options{}, false, err
	}
	if fs.NArg() > 0 {
		return options{}, false, errors.New("зайві параметри: " + strings.Join(fs.Args(), " "))
	}

	// Перевіряємо саме факт передавання прапорця, а не його значення.
	passed := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { passed[f.Name] = true })

	for _, name := range []string{"save", "input", "report"} {
		paths := map[string]string{"save": *save, "input": *input, "report": *reportPath}
		if passed[name] && strings.TrimSpace(paths[name]) == "" {
			return options{}, false, fmt.Errorf("--%s не може бути порожнім", name)
		}
	}

	opts = options{mode: *mode, save: *save, input: *input, report: *reportPath}

	switch *mode {
	case "online":
		if passed["input"] {
			return options{}, false, errors.New("--input заборонений у режимі online")
		}
		if !passed["count"] {
			return options{}, false, errors.New("потрібен прапорець --count")
		}
		if *count < analyzer.MinCount || *count > analyzer.MaxCount {
			return options{}, false, errors.New("--count має бути від 5 до 100")
		}
		s, err := dataset.NormalizeSubject(*subject)
		if err != nil {
			return options{}, false, fmt.Errorf("--subject: %w", err)
		}
		opts.count = *count
		opts.subject = s
		if passed["seed"] {
			v := *seed
			opts.seed = &v
		}
	case "offline":
		for _, name := range []string{"count", "subject", "seed", "save"} {
			if passed[name] {
				return options{}, false, fmt.Errorf("--%s заборонений у режимі offline", name)
			}
		}
		if !passed["input"] {
			opts.input = defaultInput
		}
	default:
		return options{}, false, fmt.Errorf("невідомий режим %q (очікується online або offline)", *mode)
	}

	// Один і той самий шлях для різних файлів - помилка до будь-якого запису.
	if opts.report != "" {
		other := opts.save
		if opts.mode == "offline" {
			other = opts.input
		}
		if other != "" && samePath(other, opts.report) {
			return options{}, false, errors.New("шляхи файлів мають бути різними")
		}
	}
	return opts, false, nil
}

func samePath(a, b string) bool {
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	return absA == absB
}

func runAnalyze(args []string, stdout, stderr io.Writer, app App) int {
	opts, help, err := parseAnalyze(args)
	if help {
		printHelp(stdout)
		return exitOK
	}
	if err != nil {
		return usageError(stderr, err.Error())
	}

	// 1. Отримуємо набір: з генератора або з файла.
	var data dataset.Dataset
	if opts.mode == "online" {
		data, err = generate(opts, app)
	} else {
		data, err = load(opts.input)
	}
	if err != nil {
		return dataError(stderr, err)
	}

	// 2. Спільний шлях для обох режимів: аналіз.
	series, err := analyzer.NewRateSeries(data.Subject, data.Values)
	if err != nil {
		return dataError(stderr, err)
	}
	result := series.Analyze()

	// 3. Готуємо обидва файли в пам'яті до будь-якого запису.
	var jsonBytes, htmlBytes []byte
	if opts.save != "" {
		if jsonBytes, err = dataset.Marshal(data); err != nil {
			return dataError(stderr, err)
		}
	}
	if opts.report != "" {
		view := report.BuildView(data, result, opts.mode, app.Now())
		if htmlBytes, err = report.Render(view); err != nil {
			return dataError(stderr, err)
		}
	}

	printReport(stdout, data.Subject, data.Values, result)

	// 4. Записуємо: спочатку JSON, потім HTML.
	jsonSaved := false
	if jsonBytes != nil {
		if err := dataset.WriteNew(opts.save, jsonBytes); err != nil {
			return dataError(stderr, err)
		}
		jsonSaved = true
		fmt.Fprintln(stdout, "\nJSON збережено:", opts.save)
	}
	if htmlBytes != nil {
		if err := dataset.WriteNew(opts.report, htmlBytes); err != nil {
			if jsonSaved {
				err = fmt.Errorf("%w (JSON-файл %q уже створено)", err, opts.save)
			}
			return dataError(stderr, err)
		}
		fmt.Fprintln(stdout, "\nHTML-звіт створено:", opts.report)
	}
	return exitOK
}

// generate викликає генератор і перевіряє його відповідь.
func generate(opts options, app App) (dataset.Dataset, error) {
	values, err := app.Generate(opts.count, opts.subject, opts.seed)
	if err != nil {
		return dataset.Dataset{}, err
	}
	if len(values) != opts.count {
		return dataset.Dataset{}, errors.New("генератор повернув неправильну кількість значень")
	}
	data := dataset.Dataset{
		Subject:     opts.subject,
		Generator:   app.Name,
		RetrievedAt: app.Now(),
		Seed:        opts.seed,
		Values:      values,
	}
	return data, nil
}

// load читає набір із файла. Генератор тут не викликається.
func load(path string) (dataset.Dataset, error) {
	f, err := os.Open(path)
	if err != nil {
		return dataset.Dataset{}, fmt.Errorf("відкриття %q: %w", path, err)
	}
	data, readErr := dataset.Read(f)
	if err := errors.Join(readErr, f.Close()); err != nil {
		return dataset.Dataset{}, fmt.Errorf("файл %q: %w", path, err)
	}
	return data, nil
}

func printHelp(w io.Writer) {
	fmt.Fprintf(w, "%s\n%s\n\n%s", appName, variant, usage)
}

func usageError(w io.Writer, message string) int {
	fmt.Fprintf(w, "Помилка: %s\n\n%s", message, usage)
	return exitUsage
}

func dataError(w io.Writer, err error) int {
	fmt.Fprintln(w, "Помилка:", err)
	return exitData
}

func printReport(w io.Writer, currency string, values []float64, result analyzer.Report) {
	fmt.Fprintln(w, "Currency:", currency)
	for i, value := range values {
		fmt.Fprintf(w, "%d) %.2f UAH\n", i+1, value)
	}

	fmt.Fprintln(w, "\n--- RESULTS ---")
	fmt.Fprintln(w, "Count:", result.Count)
	fmt.Fprintf(w, "Sum: %.2f\n", result.Sum)
	fmt.Fprintf(w, "Minimum: %.2f\n", result.Min)
	fmt.Fprintf(w, "Maximum: %.2f\n", result.Max)
	fmt.Fprintf(w, "Average: %.2f\n", result.Average)

	fmt.Fprintln(w, "\n--- CATEGORIES ---")
	for _, c := range result.Categories {
		fmt.Fprintf(w, "%s: %d\n", c.Name, c.Count)
	}

	fmt.Fprintln(w, "\n--- REPEATS ---")
	if len(result.Repeats) == 0 {
		fmt.Fprintln(w, "No repeats")
	}
	for _, r := range result.Repeats {
		// Без округлення, щоб різні значення не виглядали однаковими.
		fmt.Fprintf(w, "%v - %d times\n", r.Value, r.Count)
	}
}

type metadata struct {
	Currency    string    `json:"currency"`
	Unit        string    `json:"unit"`
	Count       int       `json:"count"`
	Generator   string    `json:"generator"`
	RetrievedAt time.Time `json:"retrievedAt"`
	Seed        *int64    `json:"seed,omitempty"`
}

func runExportMetadata(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("export-metadata", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	input := fs.String("input", "", "")
	output := fs.String("output", "", "")

	if err := fs.Parse(args); err != nil {
		return usageError(stderr, err.Error())
	}

	if fs.NArg() > 0 || *input == "" || *output == "" {
		return usageError(stderr, "потрібні --input і --output")
	}

	if samePath(*input, *output) {
		return usageError(stderr, "шляхи файлів мають бути різними")
	}

	data, err := load(*input)
	if err != nil {
		return dataError(stderr, err)
	}

	result := metadata{
		Currency:    data.Subject,
		Unit:        dataset.Unit,
		Count:       len(data.Values),
		Generator:   data.Generator,
		RetrievedAt: data.RetrievedAt,
		Seed:        data.Seed,
	}

	content, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return dataError(stderr, err)
	}

	content = append(content, '\n')

	if err := dataset.WriteNew(*output, content); err != nil {
		return dataError(stderr, err)
	}

	fmt.Fprintln(stdout, "Metadata saved:", *output)
	return exitOK
}
