package emission

import (
	"math"
	"testing"

	"carbon-report/internal/parse"
)

func approxEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestEmissionValid(t *testing.T) {
	rec := parse.Record{Source: "electricity", Amount: 100, Unit: "kWh"}
	got, err := Emission(rec)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := 100.0 * 0.581
	if !approxEqual(got, want) {
		t.Fatalf("expected %.3f, got %.3f", want, got)
	}
}

func TestEmissionUnknownSource(t *testing.T) {
	rec := parse.Record{Source: "wind", Amount: 10, Unit: "kWh"}
	_, err := Emission(rec)
	if err == nil {
		t.Fatalf("expected error for unknown source, got nil")
	}
}

func TestTotalNilInput(t *testing.T) {
	got, err := Total(nil)
	if err != nil {
		t.Fatalf("unexpected error for nil input: %v", err)
	}
	if got != 0 {
		t.Fatalf("expected 0 for nil input, got %v", got)
	}
}
