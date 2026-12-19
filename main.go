package main

import (
	"os"
	"time"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/nburate"
)

func main() {
	app := App{
		Generate: nburateGenerate,
		Name:     "nburate",
		Now:      time.Now,
	}
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, app))
}

// nburateGenerate з'єднує CLI з навчальним генератором.
func nburateGenerate(count int, subject string, seed *int64) ([]float64, error) {
	if seed != nil {
		return nburate.GenerateWithSeed(count, subject, *seed)
	}
	return nburate.Generate(count, subject)
}
