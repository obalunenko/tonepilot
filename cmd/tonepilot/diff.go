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

// maxPrinted keeps the console readable. The report lists every difference.
const maxPrinted = 20

type diffOptions struct {
	base, candidate, request, report string
	reexport                         bool
}

// diff compares two Livesets, writes a report and returns the exit code.
func diff(args []string, stdout, stderr io.Writer) int {
	opts, err := parseDiffOptions(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return exitOK
	}
	if err != nil {
		return exitUsage
	}

	r := newReport("diff")
	request := compareFiles(opts, &r)
	if err := r.write(opts.report); err != nil {
		fmt.Fprintf(stderr, "tonepilot: write report: %v\n", err)
		return exitFailure
	}

	printDifferences(stdout, r, request)
	if r.Reason != nil {
		printReason(stderr, *r.Reason)
		return exitFailure
	}
	return exitOK
}

// parseDiffOptions reports its errors to stderr itself, like the flag package.
func parseDiffOptions(args []string, stderr io.Writer) (diffOptions, error) {
	var opts diffOptions
	flags := flag.NewFlagSet("tonepilot diff", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&opts.base, "base", "", "source Liveset `file`")
	flags.StringVar(&opts.candidate, "candidate", "", "Liveset `file` to compare with the source")
	flags.StringVar(&opts.request, "request", "", "edit request `file`, its change must be the only one")
	flags.BoolVar(&opts.reexport, "reexport", false, "also allow the known service fields that Tone Studio changes on export")
	flags.StringVar(&opts.report, "report", "", "new `file` for the report")
	if err := flags.Parse(args); err != nil {
		return diffOptions{}, err
	}

	var err error
	switch {
	case flags.NArg() > 0:
		err = fmt.Errorf("unexpected argument %q", flags.Arg(0))
	case opts.base == "" || opts.candidate == "" || opts.report == "":
		err = errors.New("--base, --candidate and --report are required")
	}
	if err != nil {
		fmt.Fprintf(stderr, "tonepilot diff: %v\n", err)
		flags.Usage()
	}
	return opts, err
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

	candidate, err := tslfile.Read(opts.candidate)
	if err != nil {
		r.reject(patch.Rejection{Code: patch.UnreadableCandidate, Message: describe(err)})
	} else {
		r.Result.SHA256 = candidate.SHA256
		r.addResult(patch.Check(base, candidate, policy))
	}

	recheckSource(opts.base, r)
	return policy.Request
}

// recheckSource rejects the run if the source changed after it was read,
// because then the verdict belongs to another file.
func recheckSource(path string, r *report) {
	after, err := tslfile.Checksum(path)
	r.Source.SHA256After = after
	if err != nil || after != r.Source.SHA256Before {
		r.reject(patch.Rejection{Code: patch.SourceChanged, Message: "the source file changed during the run"})
	}
}

func readRequest(path string) (patch.Request, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return patch.Request{}, err
	}
	return patch.ParseRequest(data)
}

// describe drops file paths from an error, because a reason may be copied to
// the project journal.
func describe(err error) string {
	if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
		return fmt.Sprintf("%s: %v", pathErr.Op, pathErr.Err)
	}
	return err.Error()
}

// printDifferences shows values only for allowed differences.
func printDifferences(w io.Writer, r report, request *patch.Request) {
	if r.Status == statusAccepted {
		if len(r.Differences) == 0 {
			fmt.Fprintln(w, "accepted: no differences")
			return
		}
		fmt.Fprintf(w, "accepted: %d allowed\n", len(r.Differences))
	}

	for i, d := range r.Differences {
		if i == maxPrinted {
			fmt.Fprintf(w, "  %d more in the report\n", len(r.Differences)-maxPrinted)
			return
		}
		switch d.AllowedAs {
		case patch.Requested:
			fmt.Fprintf(w, "  %s %s %s -> %s (requested: %s %d -> %d)\n",
				d.Path, d.Kind, d.Old, d.New, request.Parameter, request.Old, request.New)
		case patch.Volatile:
			fmt.Fprintf(w, "  %s %s %s -> %s (volatile)\n", d.Path, d.Kind, d.Old, d.New)
		default:
			fmt.Fprintf(w, "  %s %s\n", d.Path, d.Kind)
		}
	}
}

func printReason(w io.Writer, reason reportReason) {
	fmt.Fprintf(w, "rejected: %s: %s", reason.Code, reason.Message)
	if reason.Path != "" {
		fmt.Fprintf(w, " (%s)", reason.Path)
	}
	fmt.Fprintln(w)
}
