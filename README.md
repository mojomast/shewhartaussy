# Shewharta

Shewharta is a Go CLI that brings statistical process control (SPC) to small-business signal timing. It helps owners decide whether a metric change is ordinary common-cause variation, a watch-worthy drift, or a special-cause signal that deserves investigation before changing prices, staffing, offers, or policies.

The tool is intentionally local and conservative: it reads simple CSV files, computes XmR-style control limits from a stable baseline, detects transparent run rules, warns about overcontrol, and exports a plain-language business signal log.

## Why it exists

Most tiny-business dashboards show trends and red/green thresholds, which encourages overreaction. Shewharta instead asks the SPC question: **is this process still behaving normally, or is there evidence of a real signal?**

Use it for metrics like:

- weekly bookings or consultation calls
- quote acceptance rate
- refund count
- average days-to-pay
- fulfillment time
- walk-in traffic
- missed appointments
- review score

## Install

```bash
go install github.com/mojomast/shewhartaussy@latest
```

Or build from source:

```bash
git clone https://github.com/mojomast/shewhartaussy.git
cd shewhartaussy
go build -o shewharta .
```

## CSV input format

Required columns are `metric`, `date`, and `value`. Optional columns provide units, metric type, process-change markers, and intervention notes.

```csv
metric,date,value,unit,type,cadence,desired_direction,note,process_change,action
Weekly bookings,2026-01-05,21,bookings,count,weekly,increase_good,,,
Weekly bookings,2026-01-12,22,bookings,count,weekly,increase_good,,,
Weekly bookings,2026-03-02,9,bookings,count,weekly,increase_good,ad channel paused,,discounted quickly
```

Supported metric types:

- `count`
- `amount`
- `rate` (use `value` and optional `denominator`)
- `duration`

Dates accept `YYYY-MM-DD`.

## Usage

Print a sample CSV:

```bash
shewharta --sample > metrics.csv
```

Analyze a file using the first 8 points as the baseline:

```bash
shewharta --input metrics.csv --baseline 8
```

Export Markdown for a staff meeting or owner review:

```bash
shewharta --input metrics.csv --baseline 8 --format markdown > SIGNAL-LOG.md
```

Export JSON for downstream tools:

```bash
shewharta --input metrics.csv --baseline 8 --format json > signal-log.json
```

## What Shewharta detects

- **Insufficient baseline** — refuses confident limits until enough stable observations exist.
- **Beyond-limit point** — a value outside the computed lower/upper control limits.
- **Sustained run** — repeated points on one side of the center line.
- **Monotonic trend** — a six-point drift that deserves watchful attention.
- **Process-change context** — points near marked process changes are labeled as context-sensitive before resetting baselines.
- **Overcontrol risk** — repeated interventions without special-cause evidence are flagged.

## Architecture

```text
CSV input
  └── pkg/shewharta/csvio.go      parse metrics, observations, changes, notes
      └── pkg/shewharta/engine.go compute XmR limits and run-rule signals
          └── pkg/shewharta/render.go render text, Markdown, JSON, sparklines
              └── main.go             CLI flags and exit codes
```

The implementation uses only the Go standard library.

## Test

```bash
go test ./...
```

The test suite covers CSV parsing, metric ID normalization, XmR limit computation, insufficient baselines, beyond-limit signals, run signals, trend signals, process-change handling, overcontrol warnings, rendering, JSON validity, rate handling, and formatting.

## Limitations

Shewharta is decision support, not statistical proof. It does not forecast revenue, connect to bank accounts, infer causality, or replace a professional quality engineer. Its purpose is to slow down panic decisions and make genuine process shifts easier to notice.
