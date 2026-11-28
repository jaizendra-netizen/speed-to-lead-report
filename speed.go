// Package speed measures speed to lead: minutes between a lead arriving and the first human touch.
package speed

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
	"time"
)

// Report summarises response times.
type Report struct {
	Leads       int     // rows read
	Answered    int     // rows with a first touch
	Unanswered  int     // rows with no first touch
	MedianMin   float64 // median minutes to first touch
	P90Min      float64 // 90th percentile minutes
	WithinSLA   int     // answered within the SLA
	SLAMinutes  float64
	ShareWithin float64 // WithinSLA / Leads (unanswered count as misses)
}

// Percentile returns the p-th percentile (0 to 100) of sorted values using linear interpolation.
func Percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if len(sorted) == 1 {
		return sorted[0]
	}
	r := p / 100 * float64(len(sorted)-1)
	lo := int(math.Floor(r))
	hi := int(math.Ceil(r))
	return sorted[lo] + (sorted[hi]-sorted[lo])*(r-float64(lo))
}

// FromCSV reads rows of lead_created,first_touch (RFC 3339; first_touch may be empty) with an optional header.
func FromCSV(r io.Reader, slaMinutes float64) (Report, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	var mins []float64
	rep := Report{SLAMinutes: slaMinutes}
	for line := 1; ; line++ {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return rep, err
		}
		if len(rec) == 0 || strings.TrimSpace(rec[0]) == "" {
			continue
		}
		created, err := time.Parse(time.RFC3339, strings.TrimSpace(rec[0]))
		if err != nil {
			if line == 1 {
				continue // header
			}
			return rep, fmt.Errorf("line %d: lead_created is not RFC 3339: %q", line, rec[0])
		}
		rep.Leads++
		if len(rec) < 2 || strings.TrimSpace(rec[1]) == "" {
			rep.Unanswered++
			continue
		}
		touch, err := time.Parse(time.RFC3339, strings.TrimSpace(rec[1]))
		if err != nil {
			return rep, fmt.Errorf("line %d: first_touch is not RFC 3339: %q", line, rec[1])
		}
		m := touch.Sub(created).Minutes()
		if m < 0 {
			return rep, fmt.Errorf("line %d: first touch is before the lead was created", line)
		}
		mins = append(mins, m)
		rep.Answered++
		if m <= slaMinutes {
			rep.WithinSLA++
		}
	}
	sort.Float64s(mins)
	rep.MedianMin = Percentile(mins, 50)
	rep.P90Min = Percentile(mins, 90)
	if rep.Leads > 0 {
		rep.ShareWithin = float64(rep.WithinSLA) / float64(rep.Leads)
	}
	return rep, nil
}

// String renders the report as plain text.
func (r Report) String() string {
	return fmt.Sprintf("leads %d, answered %d, unanswered %d\nmedian %.1f min, p90 %.1f min\nwithin %.0f min: %d of %d (%.0f%%)\n",
		r.Leads, r.Answered, r.Unanswered, r.MedianMin, r.P90Min, r.SLAMinutes, r.WithinSLA, r.Leads, r.ShareWithin*100)
}
