package shewharta

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func d(s string) time.Time { t, _ := time.Parse("2006-01-02", s); return t }

func sampleObs(vals ...float64) []Observation {
	out := []Observation{}
	for i, v := range vals {
		out = append(out, Observation{MetricID: "bookings", Date: d("2026-01-01").AddDate(0, 0, 7*i), Value: v})
	}
	return out
}
func metric() MetricCard {
	return MetricCard{ID: "bookings", Name: "Weekly bookings", Unit: "bookings", Cadence: "weekly", Type: TypeCount, DesiredDirection: DirectionIncreaseGood, MinimumBaselinePoints: 8}
}

func TestNormalizeMetricID(t *testing.T) {
	if got := NormalizeMetricID(" Weekly Bookings! "); got != "weekly-bookings" {
		t.Fatalf("got %s", got)
	}
}
func TestComputeLimitsInsufficient(t *testing.T) {
	lim, w := ComputeLimits(metric(), sampleObs(1, 2, 3), 0)
	if lim != nil || len(w) == 0 {
		t.Fatalf("expected insufficient baseline")
	}
}
func TestComputeLimitsXmR(t *testing.T) {
	lim, _ := ComputeLimits(metric(), sampleObs(20, 21, 22, 20, 21, 22, 20, 21), 8)
	if lim == nil || lim.CenterLine < 20 || lim.UpperLimit <= lim.CenterLine {
		t.Fatalf("bad limits %+v", lim)
	}
}
func TestBeyondLimitSignal(t *testing.T) {
	a := AnalyzeMetric(metric(), sampleObs(20, 21, 22, 20, 21, 22, 20, 21, 40), nil, nil, 8)
	last := a.Signals[len(a.Signals)-1]
	if last.Rule != RuleBeyondLimit || last.Severity != SeveritySignal {
		t.Fatalf("got %+v", last)
	}
}
func TestRunRuleSignal(t *testing.T) {
	a := AnalyzeMetric(metric(), sampleObs(10, 11, 10, 11, 10, 11, 10, 11, 13, 13, 13, 13, 13, 13, 13, 13), nil, nil, 8)
	found := false
	for _, s := range a.Signals {
		if s.Rule == RuleRun {
			found = true
		}
	}
	if !found {
		t.Fatal("expected run signal")
	}
}
func TestTrendSignal(t *testing.T) {
	// A deliberately wide baseline keeps the six-point drift inside limits so
	// the trend rule, not the beyond-limit rule, is exercised.
	a := AnalyzeMetric(metric(), sampleObs(10, 14, 10, 14, 10, 14, 10, 14, 11, 12, 13, 14, 15, 16), nil, nil, 8)
	found := false
	for _, s := range a.Signals {
		if s.Rule == RuleTrend {
			found = true
		}
	}
	if !found {
		t.Fatal("expected trend signal")
	}
}
func TestProcessChangeSuppressesPoint(t *testing.T) {
	obs := sampleObs(20, 21, 22, 20, 21, 22, 20, 21, 40)
	ch := []ProcessChange{{Date: obs[8].Date, Label: "new campaign", AffectedMetricIDs: []string{"bookings"}}}
	a := AnalyzeMetric(metric(), obs, ch, nil, 8)
	if a.Signals[8].Rule != RuleProcessChange {
		t.Fatalf("got %+v", a.Signals[8])
	}
}
func TestOvercontrolWarning(t *testing.T) {
	obs := sampleObs(20, 21, 22, 20, 21, 22, 20, 21, 21, 20)
	notes := []InterventionNote{{MetricID: "bookings", Date: obs[8].Date, Action: "discount"}, {MetricID: "bookings", Date: obs[9].Date, Action: "new ad"}}
	a := AnalyzeMetric(metric(), obs, nil, notes, 8)
	if len(a.Warnings) == 0 || !strings.Contains(a.Warnings[len(a.Warnings)-1], "overcontrol") {
		t.Fatalf("warnings %+v", a.Warnings)
	}
}
func TestCSVReader(t *testing.T) {
	csv := "metric,date,value,unit,type\nBookings,2026-01-01,10,bookings,count\nBookings,2026-01-08,11,bookings,count\n"
	ds, err := ReadObservationsCSV(strings.NewReader(csv))
	if err != nil || len(ds.Metrics) != 1 || len(ds.Observations) != 2 {
		t.Fatalf("%+v %v", ds, err)
	}
}
func TestRateDisplayValue(t *testing.T) {
	got := DisplayValue(Observation{Value: 7, Denominator: 10}, TypeRate)
	if got != 0.7 {
		t.Fatalf("got %v", got)
	}
}
func TestRenderTextIncludesAdvice(t *testing.T) {
	a := AnalyzeMetric(metric(), sampleObs(20, 21, 22, 20, 21, 22, 20, 21, 40), nil, nil, 8)
	var b bytes.Buffer
	RenderText(&b, PortfolioReport{Analyses: []Analysis{a}})
	if !strings.Contains(b.String(), "SHEWHARTA") || !strings.Contains(b.String(), "Advice") {
		t.Fatal(b.String())
	}
}
func TestRenderJSONValid(t *testing.T) {
	a := AnalyzeMetric(metric(), sampleObs(20, 21, 22, 20, 21, 22, 20, 21, 40), nil, nil, 8)
	var b bytes.Buffer
	if err := RenderJSON(&b, PortfolioReport{Analyses: []Analysis{a}}); err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(b.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
}
func TestMedian(t *testing.T) {
	if Median([]float64{3, 1, 2}) != 2 {
		t.Fatal("median odd")
	}
	if Median([]float64{4, 2}) != 3 {
		t.Fatal("median even")
	}
}
func TestFormatPercent(t *testing.T) {
	if got := FormatValue(.42, "%", TypeRate); got != "42.0%" {
		t.Fatalf("got %s", got)
	}
}
