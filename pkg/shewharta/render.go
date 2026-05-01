package shewharta

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

func RenderText(w io.Writer, report PortfolioReport) {
	fmt.Fprintln(w, "SHEWHARTA BUSINESS SIGNAL LOG")
	fmt.Fprintln(w, strings.Repeat("=", 32))
	for _, a := range report.Analyses {
		fmt.Fprintf(w, "\nMetric: %s (%s, %s)\n", a.Metric.Name, a.Metric.Type, a.Metric.Cadence)
		if a.Limits == nil {
			fmt.Fprintln(w, "Baseline: insufficient stable data")
		} else {
			fmt.Fprintf(w, "Baseline: %s to %s, n=%d, center=%s, LCL=%s, UCL=%s\n", a.Limits.BaselineStart.Format("2006-01-02"), a.Limits.BaselineEnd.Format("2006-01-02"), a.Limits.BaselineN, FormatValue(a.Limits.CenterLine, a.Metric.Unit, a.Metric.Type), FormatValue(a.Limits.LowerLimit, a.Metric.Unit, a.Metric.Type), FormatValue(a.Limits.UpperLimit, a.Metric.Unit, a.Metric.Type))
		}
		if len(a.Warnings) > 0 {
			fmt.Fprintln(w, "Warnings:")
			for _, x := range a.Warnings {
				fmt.Fprintf(w, "  - %s\n", x)
			}
		}
		fmt.Fprintln(w, "Signals:")
		any := false
		for _, s := range a.Signals {
			if s.Severity != SeverityNormal {
				any = true
				fmt.Fprintf(w, "  [%s] %s %s = %s — %s\n", strings.ToUpper(string(s.Severity)), s.Date.Format("2006-01-02"), s.Rule, FormatValue(s.Value, a.Metric.Unit, a.Metric.Type), s.Explanation)
			}
		}
		if !any {
			fmt.Fprintln(w, "  none — common-cause variation only")
		}
		fmt.Fprintln(w, "Advice:")
		for _, x := range a.Advice {
			fmt.Fprintf(w, "  - %s\n", x)
		}
		RenderSparkline(w, a)
	}
}

func RenderJSON(w io.Writer, report PortfolioReport) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(report)
}

func RenderMarkdown(w io.Writer, report PortfolioReport) {
	fmt.Fprintln(w, "# Shewharta Business Signal Log")
	for _, a := range report.Analyses {
		fmt.Fprintf(w, "\n## %s\n\n", a.Metric.Name)
		if a.Limits != nil {
			fmt.Fprintf(w, "- Center line: **%s**\n- Lower control limit: **%s**\n- Upper control limit: **%s**\n", FormatValue(a.Limits.CenterLine, a.Metric.Unit, a.Metric.Type), FormatValue(a.Limits.LowerLimit, a.Metric.Unit, a.Metric.Type), FormatValue(a.Limits.UpperLimit, a.Metric.Unit, a.Metric.Type))
		} else {
			fmt.Fprintln(w, "- Baseline: **insufficient stable data**")
		}
		fmt.Fprintln(w, "\n### Signal Inbox")
		any := false
		for _, s := range a.Signals {
			if s.Severity != SeverityNormal {
				any = true
				fmt.Fprintf(w, "- **%s** `%s` %s = %s — %s\n", s.Severity, s.Date.Format("2006-01-02"), s.Rule, FormatValue(s.Value, a.Metric.Unit, a.Metric.Type), s.Explanation)
			}
		}
		if !any {
			fmt.Fprintln(w, "- No special-cause signals; do not overreact yet.")
		}
		fmt.Fprintln(w, "\n### Advice")
		for _, x := range a.Advice {
			fmt.Fprintf(w, "- %s\n", x)
		}
	}
}

func RenderSparkline(w io.Writer, a Analysis) {
	if len(a.Observations) == 0 {
		return
	}
	blocks := []rune("▁▂▃▄▅▆▇█")
	vals := make([]float64, len(a.Observations))
	min, max := 0.0, 0.0
	for i, o := range a.Observations {
		vals[i] = DisplayValue(o, a.Metric.Type)
		if i == 0 || vals[i] < min {
			min = vals[i]
		}
		if i == 0 || vals[i] > max {
			max = vals[i]
		}
	}
	var b strings.Builder
	for _, v := range vals {
		idx := 0
		if max > min {
			idx = int((v-min)/(max-min)*float64(len(blocks)-1) + 0.5)
		}
		if idx < 0 {
			idx = 0
		}
		if idx >= len(blocks) {
			idx = len(blocks) - 1
		}
		b.WriteRune(blocks[idx])
	}
	fmt.Fprintf(w, "Chart: %s\n", b.String())
}
