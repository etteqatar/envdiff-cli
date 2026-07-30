// Command envdiff compares two captured environment files and reports
// added, removed, and changed keys.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"text/tabwriter"

	"github.com/etteqatar/envdiff-cli/internal/diff"
	"github.com/etteqatar/envdiff-cli/internal/envfile"
)

const (
	exitClean  = 0
	exitDiffer = 1
	exitError  = 2
)

type options struct {
	left   string
	right  string
	format string
	mask   bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseFlags(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitClean
		}
		fmt.Fprintf(stderr, "envdiff: %v\n", err)
		return exitError
	}
	left, err := envfile.Parse(opts.left)
	if err != nil {
		fmt.Fprintf(stderr, "envdiff: %v\n", err)
		return exitError
	}
	right, err := envfile.Parse(opts.right)
	if err != nil {
		fmt.Fprintf(stderr, "envdiff: %v\n", err)
		return exitError
	}
	result := diff.Compare(left, right)
	if opts.format == "json" {
		err = renderJSON(stdout, result, opts.mask)
	} else {
		err = renderTable(stdout, result, opts.mask)
	}
	if err != nil {
		fmt.Fprintf(stderr, "envdiff: %v\n", err)
		return exitError
	}
	return exitCode(result)
}

func parseFlags(args []string, stderr io.Writer) (options, error) {
	opts := options{}
	fs := flag.NewFlagSet("envdiff", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&opts.left, "left", "", "baseline environment file")
	fs.StringVar(&opts.right, "right", "", "candidate environment file")
	fs.StringVar(&opts.format, "format", "table", "output format: table or json")
	fs.BoolVar(&opts.mask, "mask", false, "replace values with a fixed marker")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: envdiff --left a.env --right b.env [flags]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return options{}, err
	}
	if fs.NArg() > 0 {
		return options{}, fmt.Errorf("unexpected arguments: %v", fs.Args())
	}
	if opts.left == "" || opts.right == "" {
		fs.Usage()
		return options{}, errors.New("both --left and --right are required")
	}
	if opts.format != "table" && opts.format != "json" {
		return options{}, fmt.Errorf("unknown format %q", opts.format)
	}
	return opts, nil
}

func exitCode(result diff.Result) int {
	if result.Empty() {
		return exitClean
	}
	return exitDiffer
}

func renderTable(w io.Writer, result diff.Result, mask bool) error {
	if result.Empty() {
		_, err := fmt.Fprintf(w, "no differences between %s and %s\n", result.Left, result.Right)
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "CHANGE\tKEY\tLEFT\tRIGHT")
	for _, change := range result.Changes {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n",
			change.Kind,
			change.Key,
			cell(change.Left, change.Kind != diff.KindAdded, mask),
			cell(change.Right, change.Kind != diff.KindRemoved, mask),
		)
	}
	return tw.Flush()
}

func cell(value string, present, mask bool) string {
	switch {
	case !present:
		return "-"
	case mask:
		return "***"
	case value == "":
		return "\"\""
	default:
		return value
	}
}

type jsonChange struct {
	Kind  string  `json:"kind"`
	Key   string  `json:"key"`
	Left  *string `json:"left,omitempty"`
	Right *string `json:"right,omitempty"`
}

type jsonReport struct {
	Left    string       `json:"left"`
	Right   string       `json:"right"`
	Clean   bool         `json:"clean"`
	Changes []jsonChange `json:"changes"`
}

func renderJSON(w io.Writer, result diff.Result, mask bool) error {
	report := jsonReport{Left: result.Left, Right: result.Right, Clean: result.Empty()}
	for _, change := range result.Changes {
		item := jsonChange{Kind: string(change.Kind), Key: change.Key}
		if change.Kind != diff.KindAdded {
			item.Left = masked(change.Left, mask)
		}
		if change.Kind != diff.KindRemoved {
			item.Right = masked(change.Right, mask)
		}
		report.Changes = append(report.Changes, item)
	}
	return json.NewEncoder(w).Encode(report)
}

func masked(value string, mask bool) *string {
	if mask {
		value = "***"
	}
	return &value
}
