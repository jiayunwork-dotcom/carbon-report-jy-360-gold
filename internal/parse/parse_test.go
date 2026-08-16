package parse

import (
	"strings"
	"testing"
)

func TestParseRecordsValid(t *testing.T) {
	const data = `timestamp,source,amount,unit
2026-01-02 09:15,electricity,100,kWh
2026-01-03 10:00,natural_gas,50,m3
2026-01-04 11:00,gasoline,20,L
`
	records, err := ParseRecords(strings.NewReader(data))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) != 3 {
		t.Fatalf("expected 3 records, got %d", len(records))
	}
	if records[0].Source != "electricity" || records[0].Amount != 100 {
		t.Fatalf("unexpected first record: %+v", records[0])
	}
	if records[2].Source != "gasoline" || records[2].Unit != "L" {
		t.Fatalf("unexpected third record: %+v", records[2])
	}
}

func TestParseRecordsBadAmount(t *testing.T) {
	cases := []string{
		`timestamp,source,amount,unit
2026-01-02 09:15,electricity,-5,kWh
`,
		`timestamp,source,amount,unit
2026-01-02 09:15,electricity,abc,kWh
`,
	}
	for i, c := range cases {
		_, err := ParseRecords(strings.NewReader(c))
		if err == nil {
			t.Fatalf("case %d: expected error for bad amount, got nil", i)
		}
	}
}

func TestParseRecordsUnknownSource(t *testing.T) {
	const data = `timestamp,source,amount,unit
2026-01-02 09:15,wind,100,kWh
`
	_, err := ParseRecords(strings.NewReader(data))
	if err == nil {
		t.Fatalf("expected error for unknown source, got nil")
	}
	if !strings.Contains(err.Error(), "unknown source") {
		t.Fatalf("expected 'unknown source' error, got %v", err)
	}
}
