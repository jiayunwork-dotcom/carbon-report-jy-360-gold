package emission

import (
	"fmt"

	"carbon-report/internal/parse"
)

// Factors maps each source to its emission factor in kg CO2 per unit.
var Factors = map[string]float64{
	"electricity": 0.581,
	"natural_gas": 2.162,
	"gasoline":    2.31,
	"diesel":      2.68,
	"coal":        2.42,
}

// ExpectedUnit maps each source to the unit it must be reported in.
var ExpectedUnit = map[string]string{
	"electricity": "kWh",
	"natural_gas": "m3",
	"gasoline":    "L",
	"diesel":      "L",
	"coal":        "kg",
}

// Emission returns the kg CO2 emitted by a single record.
func Emission(rec parse.Record) (float64, error) {
	factor, ok := Factors[rec.Source]
	if !ok {
		return 0, fmt.Errorf("unknown source: %s", rec.Source)
	}
	return rec.Amount * factor, nil
}

// Total returns the summed kg CO2 over all records, propagating any error
// from a single record. A nil slice is handled gracefully and returns 0, nil.
func Total(records []parse.Record) (float64, error) {
	total := 0.0
	for _, rec := range records {
		e, err := Emission(rec)
		if err != nil {
			return 0, err
		}
		total += e
	}
	return total, nil
}
