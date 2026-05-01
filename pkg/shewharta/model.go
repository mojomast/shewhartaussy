package shewharta

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

type MetricType string

const (
	TypeCount    MetricType = "count"
	TypeAmount   MetricType = "amount"
	TypeRate     MetricType = "rate"
	TypeDuration MetricType = "duration"
)

type DesiredDirection string

const (
	DirectionIncreaseGood DesiredDirection = "increase_good"
	DirectionDecreaseGood DesiredDirection = "decrease_good"
	DirectionStableGood   DesiredDirection = "stable_good"
)

type MetricCard struct {
	ID                    string
	Name                  string
	Unit                  string
	Cadence               string
	Type                  MetricType
	DesiredDirection      DesiredDirection
	MinimumBaselinePoints int
}

type Observation struct {
	MetricID    string
	Date        time.Time
	Value       float64
	Denominator float64
	Note        string
	Excluded    bool
}

type ProcessChange struct {
	Date              time.Time
	Label             string
	AffectedMetricIDs []string
	ExpectedEffect    string
	OwnerNote         string
}

type InterventionNote struct {
	MetricID       string
	Date           time.Time
	Action         string
	Rationale      string
	FollowUpResult string
}

type ControlLimitSet struct {
	MetricID      string
	BaselineStart time.Time
	BaselineEnd   time.Time
	CenterLine    float64
	UpperLimit    float64
	LowerLimit    float64
	MeanMR        float64
	Method        string
	BaselineN     int
}

type Severity string

const (
	SeverityNormal Severity = "normal"
	SeverityWatch  Severity = "watch"
	SeveritySignal Severity = "signal"
)

type RuleType string

const (
	RuleNormal          RuleType = "common_cause"
	RuleInsufficient    RuleType = "insufficient_baseline"
	RuleBeyondLimit     RuleType = "beyond_control_limit"
	RuleRun             RuleType = "sustained_run"
	RuleTrend           RuleType = "monotonic_trend"
	RuleProcessChange   RuleType = "near_process_change"
	RuleOvercontrolRisk RuleType = "overcontrol_risk"
)

type SignalEvent struct {
	MetricID    string
	MetricName  string
	Date        time.Time
	Value       float64
	Rule        RuleType
	Severity    Severity
	Explanation string
}

type Analysis struct {
	Metric       MetricCard
	Observations []Observation
	Limits       *ControlLimitSet
	Signals      []SignalEvent
	Warnings     []string
	Advice       []string
}

type PortfolioReport struct {
	Analyses []Analysis
}

func NormalizeMetricID(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "metric"
	}
	return out
}

func SortObservations(obs []Observation) []Observation {
	cp := append([]Observation(nil), obs...)
	sort.Slice(cp, func(i, j int) bool { return cp[i].Date.Before(cp[j].Date) })
	return cp
}

func DisplayValue(o Observation, mt MetricType) float64 {
	if mt == TypeRate && o.Denominator > 0 {
		return o.Value / o.Denominator
	}
	return o.Value
}

func FormatValue(v float64, unit string, mt MetricType) string {
	if mt == TypeRate || unit == "%" || strings.Contains(strings.ToLower(unit), "percent") {
		return fmt.Sprintf("%.1f%%", v*100)
	}
	if math.Abs(v) >= 100 {
		return fmt.Sprintf("%.0f %s", v, unit)
	}
	return strings.TrimSpace(fmt.Sprintf("%.2f %s", v, unit))
}
