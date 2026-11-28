package speed

import (
	"math"
	"strings"
	"testing"
)

const sample = `lead_created,first_touch
2026-11-02T09:00:00Z,2026-11-02T09:02:00Z
2026-11-02T10:00:00Z,2026-11-02T10:10:00Z
2026-11-02T11:00:00Z,2026-11-02T12:00:00Z
2026-11-02T13:00:00Z,
`

func TestReport(t *testing.T) {
	r, err := FromCSV(strings.NewReader(sample), 5)
	if err != nil {
		t.Fatal(err)
	}
	if r.Leads != 4 || r.Answered != 3 || r.Unanswered != 1 || r.WithinSLA != 1 {
		t.Fatalf("%+v", r)
	}
	if r.MedianMin != 10 {
		t.Fatalf("median %v", r.MedianMin)
	}
	if math.Abs(r.ShareWithin-0.25) > 1e-9 {
		t.Fatalf("share %v", r.ShareWithin)
	}
}

func TestPercentile(t *testing.T) {
	v := []float64{1, 2, 3, 4}
	if Percentile(v, 50) != 2.5 || Percentile(v, 100) != 4 || Percentile(nil, 50) != 0 {
		t.Fatal("percentile")
	}
}

func TestErrors(t *testing.T) {
	if _, err := FromCSV(strings.NewReader("lead_created,first_touch\n2026-11-02T09:00:00Z,2026-11-02T08:00:00Z\n"), 5); err == nil {
		t.Fatal("negative time accepted")
	}
	if _, err := FromCSV(strings.NewReader("lead_created,first_touch\nyesterday,today\n"), 5); err == nil {
		t.Fatal("bad time accepted")
	}
}

func TestStringMentionsSLA(t *testing.T) {
	r, _ := FromCSV(strings.NewReader(sample), 5)
	if !strings.Contains(r.String(), "within 5 min: 1 of 4 (25%)") {
		t.Fatal(r.String())
	}
}
