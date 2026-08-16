package report

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"carbon-report/internal/parse"
)

func approxEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func records() []parse.Record {
	return []parse.Record{
		{Timestamp: "2026-01-02 09:15", Source: "electricity", Amount: 100, Unit: "kWh"},
		{Timestamp: "2026-01-10 09:15", Source: "electricity", Amount: 100, Unit: "kWh"},
		{Timestamp: "2026-02-05 09:15", Source: "gasoline", Amount: 10, Unit: "L"},
	}
}

func TestByMonthGrouping(t *testing.T) {
	recs := records()
	byMonth, err := ByMonth(recs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	jan, ok := byMonth["2026-01"]
	if !ok {
		t.Fatalf("expected month 2026-01 to be present")
	}
	// 100 + 100 kWh electricity * 0.581 = 116.2
	wantJan := 200.0 * 0.581
	if !approxEqual(jan, wantJan) {
		t.Fatalf("2026-01: expected %.3f, got %.3f", wantJan, jan)
	}

	feb, ok := byMonth["2026-02"]
	if !ok {
		t.Fatalf("expected month 2026-02 to be present")
	}
	wantFeb := 10.0 * 2.31
	if !approxEqual(feb, wantFeb) {
		t.Fatalf("2026-02: expected %.3f, got %.3f", wantFeb, feb)
	}
}

func TestMonthlySeriesStable(t *testing.T) {
	recs := records()
	series, err := MonthlySeries(recs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(series) != 2 {
		t.Fatalf("expected 2 buckets, got %d", len(series))
	}
	if series[0].Key != "2026-01" || series[1].Key != "2026-02" {
		t.Fatalf("series not sorted ascending by month: %+v", series)
	}
	if series[0].CO2 <= 0 || series[1].CO2 <= 0 {
		t.Fatalf("buckets must have positive CO2: %+v", series)
	}
}

func TestRenderOutput(t *testing.T) {
	bySource := map[string]float64{"electricity": 116.2, "gasoline": 23.1}
	var buf bytes.Buffer
	Render(&buf, bySource, 139.3)
	out := buf.String()

	if !strings.Contains(out, "electricity: 116.2 kg CO2") {
		t.Fatalf("missing electricity line: %q", out)
	}
	if !strings.Contains(out, "gasoline: 23.1 kg CO2") {
		t.Fatalf("missing gasoline line: %q", out)
	}
	if !strings.Contains(out, "TOTAL: 139.3 kg CO2") {
		t.Fatalf("missing total line: %q", out)
	}
}
