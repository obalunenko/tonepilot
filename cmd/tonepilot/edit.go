package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/obalunenko/tonepilot/internal/adapters/tslfile"
	"github.com/obalunenko/tonepilot/internal/patch"
)

var errRejected = errors.New("the copy was rejected")

// replaceFunc returns a copy of data with one changed value. It is not trusted:
// its result is published only after an independent check.
type replaceFunc func(data []byte, path, old, replacement string) ([]byte, error)

type editOptions struct {
	source, request, out, report string
}

// edit creates a copy of a Liveset with one change and returns the exit code.
func edit(args []string, stdout, stderr io.Writer) int {
	var opts editOptions
	flags := flag.NewFlagSet("tonepilot edit", flag.ContinueOnError)
	flags.StringVar(&opts.source, "source", "", "source Liveset `file`, it is only read")
	flags.StringVar(&opts.request, "request", "", "edit request `file`")
	flags.StringVar(&opts.out, "out", "", "new `file` for the changed copy")
	flags.StringVar(&opts.report, "report", "", "new `file` for the report")
	if code, ok := parseFlags(flags, args, stderr, "source", "request", "out", "report"); !ok {
		return code
	}

	reports, err := createReport(opts.report)
	if err != nil {
		fmt.Fprintf(stderr, "tonepilot: write report: %v\n", err)
		return exitFailure
	}
	defer reports.Close()

	r := newReport("edit")
	request := createCopy(opts, tslfile.Replace, patch.Request.ImportConfirmed, &r, reports)
	// The report of an accepted copy was saved before the copy was published.
	if r.Reason != nil {
		if err := reports.save(r); err != nil {
			fmt.Fprintf(stderr, "tonepilot: write report: %v\n", err)
			return exitFailure
		}
	}
	return printOutcome(stdout, stderr, r, request)
}

// createCopy publishes the copy or fills the report with the reason of the
// refusal. The copy is experimental unless importConfirmed accepts the request.
// createCopy returns the request, if there is a valid one.
func createCopy(opts editOptions, replace replaceFunc, importConfirmed func(patch.Request) bool, r *report, reports reportFile) *patch.Request {
	request, err := readRequest(opts.request)
	if err != nil {
		r.reject(patch.Rejection{Code: patch.InvalidRequest, Message: describe(err)})
		return nil
	}

	data, err := tslfile.ReadFile(opts.source)
	if err != nil {
		r.reject(patch.Rejection{Code: patch.UnreadableSource, Message: describe(err)})
		return &request
	}
	base, err := tslfile.Parse(data)
	if err != nil {
		r.reject(patch.Rejection{Code: patch.UnreadableSource, Message: describe(err)})
		return &request
	}
	r.Source.SHA256Before = base.SHA256

	change, rejection := request.Change(base)
	if rejection != nil {
		r.reject(*rejection)
		recheckSource(opts.source, r)
		return &request
	}

	copied, err := replace(data, change.Path, change.Old, change.New)
	if err == nil {
		err = tslfile.Publish(opts.out, copied, func(temporary string) error {
			checkCandidate(r, base, opts.source, temporary, patch.Policy{Request: &request})
			if r.Reason != nil {
				return errRejected
			}
			r.Experimental = !importConfirmed(request)
			return reports.save(*r)
		})
	}
	switch {
	case err == nil || errors.Is(err, errRejected):
	case errors.Is(err, fs.ErrExist):
		r.reject(patch.Rejection{Code: patch.OutputExists, Message: "the destination exists and is not replaced"})
	default:
		r.reject(patch.Rejection{Code: patch.WriteFailed, Message: describe(err)})
		recheckSource(opts.source, r) // the failure may precede the check of the copy
	}
	return &request
}

func readRequest(path string) (patch.Request, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return patch.Request{}, err
	}
	return patch.ParseRequest(data)
}
