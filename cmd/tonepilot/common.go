package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	"github.com/obalunenko/tonepilot/internal/adapters/tslfile"
	"github.com/obalunenko/tonepilot/internal/patch"
)

// maxPrinted keeps the console readable. The report lists every difference.
const maxPrinted = 20

// parseFlags parses args and requires the named flags to be set. If ok is
// false, the command must stop with the returned exit code.
func parseFlags(flags *flag.FlagSet, args []string, stderr io.Writer, required ...string) (code int, ok bool) {
	flags.SetOutput(stderr)
	err := flags.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		return exitOK, false
	}
	if err != nil {
		return exitUsage, false // the flag package has printed the error
	}

	var missing []string
	for _, name := range required {
		if flags.Lookup(name).Value.String() == "" {
			missing = append(missing, "--"+name)
		}
	}
	switch {
	case flags.NArg() > 0:
		err = fmt.Errorf("unexpected argument %q", flags.Arg(0))
	case len(missing) > 0:
		err = fmt.Errorf("missing required flags: %s", strings.Join(missing, ", "))
	}
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", flags.Name(), err)
		flags.Usage()
		return exitUsage, false
	}
	return exitOK, true
}

// checkCandidate reads the candidate from disk and adds the verdict of the
// independent check to the report. Both commands use it.
func checkCandidate(r *report, base patch.Liveset, basePath, candidatePath string, policy patch.Policy) {
	candidate, err := tslfile.Read(candidatePath)
	if err != nil {
		r.reject(patch.Rejection{Code: patch.UnreadableCandidate, Message: describe(err)})
	} else {
		r.Result.SHA256 = candidate.SHA256
		r.addResult(patch.Check(base, candidate, policy))
	}
	recheckSource(basePath, r)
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

// describe drops file paths from an error, because a reason may be copied to
// the project journal.
func describe(err error) string {
	if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
		return fmt.Sprintf("%s: %v", pathErr.Op, pathErr.Err)
	}
	if linkErr, ok := errors.AsType[*os.LinkError](err); ok {
		return fmt.Sprintf("%s: %v", linkErr.Op, linkErr.Err)
	}
	return err.Error()
}

// printOutcome prints the verdict and returns the exit code.
func printOutcome(stdout, stderr io.Writer, r report, request *patch.Request) int {
	printDifferences(stdout, r, request)
	if r.Experimental {
		fmt.Fprintln(stdout, "experimental copy: its import into Tone Studio is not confirmed yet")
	}
	if r.Reason == nil {
		return exitOK
	}

	fmt.Fprintf(stderr, "rejected: %s: %s", r.Reason.Code, r.Reason.Message)
	if r.Reason.Path != "" {
		fmt.Fprintf(stderr, " (%s)", r.Reason.Path)
	}
	fmt.Fprintln(stderr)
	return exitFailure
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
