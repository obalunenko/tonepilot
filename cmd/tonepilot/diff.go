package main

import (
	"flag"
	"fmt"
	"io"

	"github.com/obalunenko/tonepilot/internal/adapters/tslfile"
	"github.com/obalunenko/tonepilot/internal/patch"
)

type diffOptions struct {
	base, candidate, request, report string
	reexport                         bool
}

// diff compares two Livesets, writes a report and returns the exit code.
func diff(args []string, stdout, stderr io.Writer) int {
	var opts diffOptions
	flags := flag.NewFlagSet("tonepilot diff", flag.ContinueOnError)
	flags.StringVar(&opts.base, "base", "", "source Liveset `file`")
	flags.StringVar(&opts.candidate, "candidate", "", "Liveset `file` to compare with the source")
	flags.StringVar(&opts.request, "request", "", "edit request `file`, its change must be the only one")
	flags.BoolVar(&opts.reexport, "reexport", false, "also allow the known service fields that Tone Studio changes on export")
	flags.StringVar(&opts.report, "report", "", "new `file` for the report")
	if code, ok := parseFlags(flags, args, stderr, "base", "candidate", "report"); !ok {
		return code
	}

	reports, err := createReport(opts.report)
	if err != nil {
		fmt.Fprintf(stderr, "tonepilot: write report: %v\n", err)
		return exitFailure
	}
	defer reports.Close()

	r := newReport("diff")
	request := compareFiles(opts, &r)
	if err := reports.save(r); err != nil {
		fmt.Fprintf(stderr, "tonepilot: write report: %v\n", err)
		return exitFailure
	}
	return printOutcome(stdout, stderr, r, request)
}

// compareFiles fills the report and returns the request, if there is a valid one.
func compareFiles(opts diffOptions, r *report) *patch.Request {
	policy := patch.Policy{Reexport: opts.reexport}
	if opts.request != "" {
		request, err := readRequest(opts.request)
		if err != nil {
			r.reject(patch.Rejection{Code: patch.InvalidRequest, Message: describe(err)})
			return nil
		}
		policy.Request = &request
	}

	base, err := tslfile.Read(opts.base)
	if err != nil {
		r.reject(patch.Rejection{Code: patch.UnreadableSource, Message: describe(err)})
		return policy.Request
	}
	r.Source.SHA256Before = base.SHA256

	checkCandidate(r, base, opts.base, opts.candidate, policy)
	return policy.Request
}
