package shewharta

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

const movingRangeD2 = 1.128

func ComputeLimits(metric MetricCard, observations []Observation, baselineN int) (*ControlLimitSet, []string) {
	ordered := SortObservations(observations)
	vals := make([]float64, 0, len(ordered))
	dates := make([]time.Time, 0, len(ordered))
	for _, o := range ordered {
		if o.MetricID != metric.ID || o.Excluded {
			continue
		}
		vals = append(vals, DisplayValue(o, metric.Type))
		dates = append(dates, o.Date)
	}
	minN := metric.MinimumBaselinePoints
	if minN <= 0 {
		minN = 8
	}
	if baselineN <= 0 || baselineN > len(vals) {
		baselineN = len(vals)
	}
	warnings := []string{}
	if baselineN < minN {
		warnings = append(warnings, fmt.Sprintf("collect more data: %d baseline points available, %d recommended", baselineN, minN))
		return nil, warnings
	}
	vals = vals[:baselineN]
	mean := average(vals)
	mrs := movingRanges(vals)
	meanMR := average(mrs)
	sigma := meanMR / movingRangeD2
	if len(vals) < 12 {
		warnings = append(warnings, "tiny baseline: limits are conservative decision support, not proof")
	}
	if sigma == 0 {
		sigma = fallbackSigma(vals, mean)
	}
	lower := mean - 3*sigma
	upper := mean + 3*sigma
	if lower < 0 && metric.Type != TypeAmount {
		lower = 0
	}
	return &ControlLimitSet{MetricID: metric.ID, BaselineStart: dates[0], BaselineEnd: dates[baselineN-1], CenterLine: mean, UpperLimit: upper, LowerLimit: lower, MeanMR: meanMR, Method: "XmR moving-range estimate", BaselineN: baselineN}, warnings
}

func AnalyzeMetric(metric MetricCard, observations []Observation, changes []ProcessChange, notes []InterventionNote, baselineN int) Analysis {
	relevant := []Observation{}
	for _, o := range observations {
		if o.MetricID == metric.ID {
			relevant = append(relevant, o)
		}
	}
	relevant = SortObservations(relevant)
	limits, warnings := ComputeLimits(metric, relevant, baselineN)
	signals := []SignalEvent{}
	if limits == nil {
		for _, o := range relevant {
			signals = append(signals, SignalEvent{MetricID: metric.ID, MetricName: metric.Name, Date: o.Date, Value: DisplayValue(o, metric.Type), Rule: RuleInsufficient, Severity: SeverityWatch, Explanation: "not enough stable baseline data to classify this point"})
		}
	} else {
		vals := make([]float64, len(relevant))
		for i, o := range relevant {
			vals[i] = DisplayValue(o, metric.Type)
		}
		for i, o := range relevant {
			v := vals[i]
			ev := classifyPoint(metric, o, v, vals, i, *limits, changes)
			signals = append(signals, ev)
		}
	}
	warnings = append(warnings, detectOvercontrol(metric, relevant, signals, notes)...)
	advice := buildAdvice(metric, limits, signals, warnings)
	return Analysis{Metric: metric, Observations: relevant, Limits: limits, Signals: signals, Warnings: warnings, Advice: advice}
}

func AnalyzePortfolio(metrics []MetricCard, observations []Observation, changes []ProcessChange, notes []InterventionNote, baselineN int) PortfolioReport {
	out := PortfolioReport{}
	for _, m := range metrics {
		out.Analyses = append(out.Analyses, AnalyzeMetric(m, observations, changes, notes, baselineN))
	}
	return out
}

func classifyPoint(metric MetricCard, o Observation, v float64, vals []float64, idx int, lim ControlLimitSet, changes []ProcessChange) SignalEvent {
	ev := SignalEvent{MetricID: metric.ID, MetricName: metric.Name, Date: o.Date, Value: v, Rule: RuleNormal, Severity: SeverityNormal, Explanation: "inside expected common-cause variation; do not overreact"}
	for _, c := range changes {
		if affects(c, metric.ID) && absDays(o.Date.Sub(c.Date)) <= 7 {
			ev.Rule = RuleProcessChange
			ev.Severity = SeverityWatch
			ev.Explanation = "near a marked process change; tag context before resetting baseline"
			return ev
		}
	}
	if v > lim.UpperLimit || v < lim.LowerLimit {
		ev.Rule = RuleBeyondLimit
		ev.Severity = SeveritySignal
		side := "above upper"
		if v < lim.LowerLimit {
			side = "below lower"
		}
		ev.Explanation = fmt.Sprintf("point is %s control limit; investigate likely special cause before changing routine", side)
		return ev
	}
	if idx >= 7 {
		sideCount := 0
		for j := idx - 7; j <= idx; j++ {
			if vals[j] > lim.CenterLine && v > lim.CenterLine {
				sideCount++
			}
			if vals[j] < lim.CenterLine && v < lim.CenterLine {
				sideCount++
			}
		}
		if sideCount == 8 {
			ev.Rule = RuleRun
			ev.Severity = SeveritySignal
			ev.Explanation = "eight consecutive points on one side of center line; investigate a process shift"
			return ev
		}
	}
	if idx >= 5 {
		inc, dec := true, true
		for j := idx - 5; j < idx; j++ {
			if vals[j+1] <= vals[j] {
				inc = false
			}
			if vals[j+1] >= vals[j] {
				dec = false
			}
		}
		if inc || dec {
			ev.Rule = RuleTrend
			ev.Severity = SeverityWatch
			ev.Explanation = "six-point monotonic trend; watch for emerging drift before acting"
			return ev
		}
	}
	return ev
}

func detectOvercontrol(metric MetricCard, obs []Observation, signals []SignalEvent, notes []InterventionNote) []string {
	signalByDate := map[string]bool{}
	for _, s := range signals {
		if s.Severity == SeveritySignal {
			signalByDate[s.Date.Format("2006-01-02")] = true
		}
	}
	unsignaled := 0
	for _, n := range notes {
		if n.MetricID != metric.ID {
			continue
		}
		if !signalByDate[n.Date.Format("2006-01-02")] {
			unsignaled++
		}
	}
	if unsignaled >= 2 {
		return []string{fmt.Sprintf("overcontrol guard: %d interventions logged without matching special-cause signals", unsignaled)}
	}
	return nil
}

func buildAdvice(metric MetricCard, limits *ControlLimitSet, signals []SignalEvent, warnings []string) []string {
	advice := []string{}
	if limits == nil {
		return append(advice, "Keep collecting stable observations before changing pricing, staffing, or offers.")
	}
	latestSignal := SignalEvent{}
	hasSignal := false
	for i := len(signals) - 1; i >= 0; i-- {
		if signals[i].Severity == SeveritySignal {
			latestSignal = signals[i]
			hasSignal = true
			break
		}
	}
	if hasSignal {
		advice = append(advice, fmt.Sprintf("Investigate %s on %s before resetting the baseline.", latestSignal.Rule, latestSignal.Date.Format("2006-01-02")))
	} else {
		advice = append(advice, "No special-cause signal yet; treat recent movement as noise unless more run-rule evidence appears.")
	}
	if strings.Contains(strings.ToLower(string(metric.DesiredDirection)), "decrease") {
		advice = append(advice, "Lower values are favorable for this metric; still require signal evidence before intervention.")
	}
	for _, w := range warnings {
		if strings.Contains(w, "overcontrol") {
			advice = append(advice, "Pause repeated interventions and write an investigation note first.")
		}
	}
	return advice
}

func average(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	var s float64
	for _, v := range vals {
		s += v
	}
	return s / float64(len(vals))
}
func movingRanges(vals []float64) []float64 {
	if len(vals) < 2 {
		return nil
	}
	out := make([]float64, 0, len(vals)-1)
	for i := 1; i < len(vals); i++ {
		out = append(out, math.Abs(vals[i]-vals[i-1]))
	}
	return out
}
func fallbackSigma(vals []float64, mean float64) float64 {
	var ss float64
	for _, v := range vals {
		d := v - mean
		ss += d * d
	}
	if len(vals) > 1 {
		return math.Sqrt(ss / float64(len(vals)-1))
	}
	if mean == 0 {
		return 1
	}
	return math.Abs(mean) * 0.05
}
func absDays(d time.Duration) int {
	if d < 0 {
		d = -d
	}
	return int(d.Hours() / 24)
}
func affects(c ProcessChange, metricID string) bool {
	if len(c.AffectedMetricIDs) == 0 {
		return true
	}
	for _, id := range c.AffectedMetricIDs {
		if strings.TrimSpace(id) == metricID {
			return true
		}
	}
	return false
}

func Median(vals []float64) float64 {
	cp := append([]float64(nil), vals...)
	sort.Float64s(cp)
	if len(cp) == 0 {
		return 0
	}
	mid := len(cp) / 2
	if len(cp)%2 == 1 {
		return cp[mid]
	}
	return (cp[mid-1] + cp[mid]) / 2
}
