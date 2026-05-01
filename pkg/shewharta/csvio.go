package shewharta

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

type Dataset struct {
	Metrics      []MetricCard
	Observations []Observation
	Changes      []ProcessChange
	Notes        []InterventionNote
}

func LoadObservationsCSV(path string) (Dataset, error) {
	f, err := os.Open(path)
	if err != nil {
		return Dataset{}, err
	}
	defer f.Close()
	return ReadObservationsCSV(f)
}

func ReadObservationsCSV(r io.Reader) (Dataset, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	rows, err := cr.ReadAll()
	if err != nil {
		return Dataset{}, err
	}
	if len(rows) < 2 {
		return Dataset{}, fmt.Errorf("CSV needs a header and at least one row")
	}
	header := indexHeader(rows[0])
	need := []string{"metric", "date", "value"}
	for _, n := range need {
		if _, ok := header[n]; !ok {
			return Dataset{}, fmt.Errorf("missing required column %q", n)
		}
	}
	ds := Dataset{}
	metricMap := map[string]MetricCard{}
	for line, row := range rows[1:] {
		get := func(k string) string {
			if i, ok := header[k]; ok && i < len(row) {
				return strings.TrimSpace(row[i])
			}
			return ""
		}
		metricName := get("metric")
		id := NormalizeMetricID(metricName)
		typ := MetricType(defaultString(get("type"), string(TypeAmount)))
		unit := get("unit")
		dir := DesiredDirection(defaultString(get("desired_direction"), string(DirectionStableGood)))
		if _, ok := metricMap[id]; !ok {
			metricMap[id] = MetricCard{ID: id, Name: metricName, Unit: unit, Cadence: defaultString(get("cadence"), "weekly"), Type: typ, DesiredDirection: dir, MinimumBaselinePoints: 8}
		}
		dt, err := parseDate(get("date"))
		if err != nil {
			return Dataset{}, fmt.Errorf("line %d: %w", line+2, err)
		}
		val, err := strconv.ParseFloat(get("value"), 64)
		if err != nil {
			return Dataset{}, fmt.Errorf("line %d invalid value: %w", line+2, err)
		}
		den := 0.0
		if s := get("denominator"); s != "" {
			den, err = strconv.ParseFloat(s, 64)
			if err != nil {
				return Dataset{}, fmt.Errorf("line %d invalid denominator: %w", line+2, err)
			}
		}
		excl := strings.EqualFold(get("excluded"), "true") || strings.EqualFold(get("excluded_from_baseline"), "true")
		note := get("note")
		ds.Observations = append(ds.Observations, Observation{MetricID: id, Date: dt, Value: val, Denominator: den, Note: note, Excluded: excl})
		if change := get("process_change"); change != "" {
			ds.Changes = append(ds.Changes, ProcessChange{Date: dt, Label: change, AffectedMetricIDs: []string{id}, OwnerNote: note})
		}
		if action := get("action"); action != "" {
			ds.Notes = append(ds.Notes, InterventionNote{MetricID: id, Date: dt, Action: action, Rationale: note})
		}
	}
	for _, m := range metricMap {
		ds.Metrics = append(ds.Metrics, m)
	}
	return ds, nil
}

func indexHeader(row []string) map[string]int {
	out := map[string]int{}
	for i, h := range row {
		key := strings.ToLower(strings.TrimSpace(h))
		key = strings.ReplaceAll(key, " ", "_")
		out[key] = i
	}
	return out
}
func parseDate(s string) (time.Time, error) {
	for _, layout := range []string{"2006-01-02", "2006/01/02", "1/2/2006", "2006-01"} {
		if t, e := time.Parse(layout, s); e == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid date %q", s)
}
func defaultString(s, d string) string {
	if strings.TrimSpace(s) == "" {
		return d
	}
	return s
}
