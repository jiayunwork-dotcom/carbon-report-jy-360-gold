package report

import (
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"time"

	"carbon-report/internal/emission"
	"carbon-report/internal/parse"
)

const timeLayout = "2006-01-02 15:04"

// Bucket is a single (key, CO2) aggregation result.
type Bucket struct {
	Key  string
	CO2  float64
}

// BySource sums kg CO2 per source.
func BySource(records []parse.Record) map[string]float64 {
	out := make(map[string]float64)
	for _, rec := range records {
		e, err := emission.Emission(rec)
		if err != nil {
			continue
		}
		out[rec.Source] += e
	}
	return out
}

// ByMonth sums kg CO2 per month ("2006-01" derived from each record's
// Timestamp). A malformed timestamp results in an error.
func ByMonth(records []parse.Record) (map[string]float64, error) {
	out := make(map[string]float64)
	for _, rec := range records {
		ts, err := time.Parse(timeLayout, rec.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("invalid timestamp %q: %w", rec.Timestamp, err)
		}
		month := ts.Format("2006-01")
		e, err := emission.Emission(rec)
		if err != nil {
			return nil, err
		}
		out[month] += e
	}
	return out, nil
}

// MonthlySeries builds a per-month aggregation and returns it sorted ascending
// by month using a stable sort.
func MonthlySeries(records []parse.Record) ([]Bucket, error) {
	byMonth, err := ByMonth(records)
	if err != nil {
		return nil, err
	}
	buckets := make([]Bucket, 0, len(byMonth))
	for k, v := range byMonth {
		buckets = append(buckets, Bucket{Key: k, CO2: v})
	}
	sort.SliceStable(buckets, func(i, j int) bool {
		return buckets[i].Key < buckets[j].Key
	})
	return buckets, nil
}

// Render writes a plain-text report: one line per source and a total line.
func Render(w io.Writer, bySource map[string]float64, total float64) {
	sources := make([]string, 0, len(bySource))
	for s := range bySource {
		sources = append(sources, s)
	}
	sort.Strings(sources)
	for _, s := range sources {
		fmt.Fprintf(w, "%s: %s kg CO2\n", s, formatFloat(bySource[s]))
	}
	fmt.Fprintf(w, "TOTAL: %s kg CO2\n", formatFloat(total))
}

func formatFloat(v float64) string {
	return strconv.FormatFloat(math.Round(v*1000)/1000, 'f', -1, 64)
}
