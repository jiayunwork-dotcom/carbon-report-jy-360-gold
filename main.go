package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"

	"carbon-report/internal/emission"
	"carbon-report/internal/parse"
	"carbon-report/internal/report"
)

const usageText = `carbon-report: read energy CSV and print a CO2 emission report.

usage:
  carbon-report -input energy.csv [-format text|json]

flags:
  -input   path to the CSV file (required)
  -format  output format: text (default) or json
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		if _, ok := err.(usageError); ok {
			os.Exit(2)
		}
		os.Exit(1)
	}
}

// usageError signals an invalid/missing -input (or bad flags) and maps to
// exit code 2. Any other error maps to exit code 1. This keeps the program
// from ever panicking on bad input.
type usageError struct{ err error }

func (u usageError) Error() string {
	if u.err != nil {
		return "invalid input: " + u.err.Error()
	}
	return "missing -input"
}

func (u usageError) Unwrap() error { return u.err }

func run(args []string) error {
	fs := flag.NewFlagSet("carbon-report", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = func() { fmt.Fprint(os.Stderr, usageText) }

	input := fs.String("input", "", "path to the CSV file")
	format := fs.String("format", "text", "output format: text or json")

	if err := fs.Parse(args); err != nil {
		fmt.Fprint(os.Stderr, usageText)
		return usageError{}
	}
	if *input == "" {
		fmt.Fprint(os.Stderr, usageText)
		return usageError{}
	}

	f, err := os.Open(*input)
	if err != nil {
		return usageError{err}
	}
	defer f.Close()

	records, err := parse.ParseRecords(f)
	if err != nil {
		return err
	}

	total, err := emission.Total(records)
	if err != nil {
		return err
	}

	bySource := report.BySource(records)

	switch *format {
	case "json":
		return renderJSON(os.Stdout, bySource, total)
	case "text":
		report.Render(os.Stdout, bySource, total)
		return nil
	default:
		return usageError{fmt.Errorf("unknown format %q", *format)}
	}
}

func renderJSON(w *os.File, bySource map[string]float64, total float64) error {
	rounded := make(map[string]float64, len(bySource))
	for k, v := range bySource {
		rounded[k] = math.Round(v*1000) / 1000
	}
	payload := struct {
		BySource map[string]float64 `json:"by_source"`
		Total    float64            `json:"total"`
	}{
		BySource: rounded,
		Total:    math.Round(total*1000) / 1000,
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(payload)
}
