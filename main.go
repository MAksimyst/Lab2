package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/MAksimyst/repository/analyzer"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/nburate"
)

const (
	appName = "Аналізатор курсів валют"
	variant = "Варіант № 13: курси валют НБУ"
	version = "3.0.0"

	maxSubjectLength = 100

	exitOK    = 0
	exitData  = 1
	exitUsage = 2
)

const usage = `Команди:
  analyze --count N --subject КОД [--seed N]
  help
  version

Прапорці analyze:
  --count    кількість значень, від 5 до 100 (обов'язковий)
  --subject  код валюти, наприклад USD (обов'язковий)
  --seed     число для відтворюваної генерації (необов'язковий)
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run обирає підкоманду та повертає код завершення.
func run(args []string, stdout, stderr io.Writer) int {
	// go run . -- ... передає програмі й сам роздільник "--".
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}

	if len(args) == 0 {
		return usageError(stderr, "не вказано команду")
	}

	switch args[0] {
	case "analyze":
		return runAnalyze(args[1:], stdout, stderr)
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

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // повідомлення виводимо самі
	count := fs.Int("count", 0, "")
	subject := fs.String("subject", "", "")
	seed := fs.Int64("seed", 0, "")

	err := fs.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		printHelp(stdout)
		return exitOK
	}
	if err != nil {
		return usageError(stderr, err.Error())
	}
	if fs.NArg() > 0 {
		return usageError(stderr, "зайві параметри: "+strings.Join(fs.Args(), " "))
	}

	// Запам'ятовуємо, які прапорці передав користувач.
	passed := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { passed[f.Name] = true })

	if !passed["count"] {
		return usageError(stderr, "потрібен прапорець --count")
	}
	if *count < analyzer.MinCount || *count > analyzer.MaxCount {
		return usageError(stderr, "--count має бути від 5 до 100")
	}

	currency := strings.ToUpper(strings.TrimSpace(*subject))
	if currency == "" {
		return usageError(stderr, "потрібен непорожній --subject")
	}
	if utf8.RuneCountInString(currency) > maxSubjectLength {
		return usageError(stderr, "--subject довший за 100 символів")
	}

	var values []float64
	if passed["seed"] {
		values, err = nburate.GenerateWithSeed(*count, currency, *seed)
	} else {
		values, err = nburate.Generate(*count, currency)
	}
	if err != nil {
		return dataError(stderr, err)
	}
	if len(values) != *count {
		return dataError(stderr, errors.New("генератор повернув неправильну кількість значень"))
	}

	series, err := analyzer.NewRateSeries(currency, values)
	if err != nil {
		return dataError(stderr, err)
	}

	printReport(stdout, currency, values, series.Analyze())
	return exitOK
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

func printReport(w io.Writer, currency string, values []float64, report analyzer.Report) {
	fmt.Fprintln(w, "Currency:", currency)
	for i, value := range values {
		fmt.Fprintf(w, "%d) %.2f UAH\n", i+1, value)
	}

	fmt.Fprintln(w, "\n--- RESULTS ---")
	fmt.Fprintln(w, "Count:", report.Count)
	fmt.Fprintf(w, "Sum: %.2f\n", report.Sum)
	fmt.Fprintf(w, "Minimum: %.2f\n", report.Min)
	fmt.Fprintf(w, "Maximum: %.2f\n", report.Max)
	fmt.Fprintf(w, "Average: %.2f\n", report.Average)

	fmt.Fprintln(w, "\n--- CATEGORIES ---")
	for _, c := range report.Categories {
		fmt.Fprintf(w, "%s: %d\n", c.Name, c.Count)
	}

	fmt.Fprintln(w, "\n--- REPEATS ---")
	if len(report.Repeats) == 0 {
		fmt.Fprintln(w, "No repeats")
	}
	for _, r := range report.Repeats {
		// Без округлення, щоб різні значення не виглядали однаковими.
		fmt.Fprintf(w, "%v - %d times\n", r.Value, r.Count)
	}
}
