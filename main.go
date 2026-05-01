package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/mojomast/shewhartaussy/pkg/shewharta"
)

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	fs := flag.NewFlagSet("shewharta", flag.ContinueOnError)
	input := fs.String("input", "", "CSV file with metric,date,value columns")
	format := fs.String("format", "text", "output format: text, markdown, json")
	baseline := fs.Int("baseline", 0, "number of leading observations to use as baseline (default: all)")
	sample := fs.Bool("sample", false, "print sample CSV")
	fs.SetOutput(os.Stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *sample {
		fmt.Print(sampleCSV)
		return 0
	}
	if *input == "" {
		fmt.Fprintln(os.Stderr, "usage: shewharta --input metrics.csv [--format text|markdown|json] [--baseline 12]")
		return 2
	}
	ds, err := shewharta.LoadObservationsCSV(*input)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	report := shewharta.AnalyzePortfolio(ds.Metrics, ds.Observations, ds.Changes, ds.Notes, *baseline)
	switch *format {
	case "text":
		shewharta.RenderText(os.Stdout, report)
	case "markdown", "md":
		shewharta.RenderMarkdown(os.Stdout, report)
	case "json":
		if err := shewharta.RenderJSON(os.Stdout, report); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown format:", *format)
		return 2
	}
	return 0
}

const sampleCSV = `metric,date,value,unit,type,cadence,desired_direction,note,process_change,action
Weekly bookings,2026-01-05,21,bookings,count,weekly,increase_good,,,
Weekly bookings,2026-01-12,22,bookings,count,weekly,increase_good,,,
Weekly bookings,2026-01-19,20,bookings,count,weekly,increase_good,,,
Weekly bookings,2026-01-26,23,bookings,count,weekly,increase_good,,,
Weekly bookings,2026-02-02,21,bookings,count,weekly,increase_good,,,
Weekly bookings,2026-02-09,22,bookings,count,weekly,increase_good,,,
Weekly bookings,2026-02-16,20,bookings,count,weekly,increase_good,,,
Weekly bookings,2026-02-23,21,bookings,count,weekly,increase_good,,,
Weekly bookings,2026-03-02,9,bookings,count,weekly,increase_good,ad channel paused,,discounted quickly
Weekly bookings,2026-03-09,10,bookings,count,weekly,increase_good,second weak week,,changed offer
Weekly bookings,2026-03-16,11,bookings,count,weekly,increase_good,new local competitor,,
`
