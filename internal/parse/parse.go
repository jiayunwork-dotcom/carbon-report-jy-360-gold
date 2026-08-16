package parse

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Record is a single validated energy consumption event.
type Record struct {
	Timestamp string
	Source    string
	Amount    float64
	Unit      string
}

// expectedUnit maps each known source to the unit it must be reported in.
var expectedUnit = map[string]string{
	"electricity": "kWh",
	"natural_gas": "m3",
	"gasoline":    "L",
	"diesel":      "L",
	"coal":        "kg",
}

// ParseRecords reads CSV rows from r and returns validated records.
//
// If the first row's first cell equals "timestamp" it is treated as a header
// and skipped. Every data row must have exactly 4 fields. The amount must be a
// valid positive float64; the source must be known; the unit must match the
// expected unit for that source.
func ParseRecords(r io.Reader) ([]Record, error) {
	cr := csv.NewReader(r)
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read csv: %w", err)
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("no data rows")
	}

	start := 0
	firstCell := strings.TrimPrefix(rows[0][0], "\ufeff")
	if firstCell == "timestamp" {
		start = 1
	}

	records := make([]Record, 0, len(rows)-start)
	for i := start; i < len(rows); i++ {
		row := rows[i]
		if len(row) != 4 {
			return nil, fmt.Errorf("row %d: expected 4 fields, got %d", i+1, len(row))
		}

		source := row[1]
		expected, ok := expectedUnit[source]
		if !ok {
			return nil, fmt.Errorf("unknown source: %s", source)
		}

		amount, err := strconv.ParseFloat(row[2], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid amount: %s", row[2])
		}
		if amount <= 0 {
			return nil, fmt.Errorf("amount must be positive")
		}

		unit := row[3]
		if unit != expected {
			return nil, fmt.Errorf("unit mismatch for %s: got %s want %s", source, unit, expected)
		}

		records = append(records, Record{
			Timestamp: row[0],
			Source:    source,
			Amount:    amount,
			Unit:      unit,
		})
	}

	return records, nil
}
