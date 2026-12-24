package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/obalunenko/tonepilot/internal/adapters/tslfile"
	"github.com/obalunenko/tonepilot/internal/patch"
)

func TestEditCreatesCopy(t *testing.T) {
	source := filepath.Join(t.TempDir(), "A.tsl")
	original := readFile(t, sourceFile)
	writeFile(t, source, original)

	got := runEdit(t, source, requestFile)

	if got.code != exitOK {
		t.Fatalf("exit code = %d, want %d, stderr: %s", got.code, exitOK, got.stderr)
	}
	if !bytes.Equal(readFile(t, got.out), readFile(t, editedFile)) {
		t.Error("copy differs from the edited fixture")
	}
	if !bytes.Equal(readFile(t, source), original) {
		t.Error("source file changed")
	}
	checkOutput(t, "stdout", got.stdout, `/data/0/0/paramSet/MEMORY%AMP/3 changed "32" -> "33" (requested: amp.params.gain 50 -> 51)`)
	if strings.Contains(got.stdout, "experimental") {
		t.Errorf("stdout = %q, want no experimental mark for a confirmed parameter", got.stdout)
	}
	checkOutput(t, "stderr", got.stderr, "")

	r := got.report
	if r.Command != "edit" || r.Status != statusAccepted || r.Experimental || len(r.Differences) != 1 {
		t.Errorf("report = %+v", r)
	}
	if r.Source.SHA256Before != sourceSHA256 || r.Source.SHA256After != sourceSHA256 || r.Result.SHA256 != editedSHA256 {
		t.Errorf("report checksums = %+v, %+v", r.Source, r.Result)
	}
}

func TestEditKeepsUnknownFields(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "A.tsl")
	data := bytes.ReplaceAll(readFile(t, sourceFile), []byte(`{"memo":`), []byte(`{"x_new": {"b":1,"a":[null]},"memo":`))
	writeFile(t, source, data)

	got := runEdit(t, source, requestFor(t, source, nil))

	if got.code != exitOK {
		t.Fatalf("exit code = %d, want %d, stderr: %s", got.code, exitOK, got.stderr)
	}
	want := bytes.Replace(data, []byte(`"MEMORY%AMP":["00","01","00","32"`), []byte(`"MEMORY%AMP":["00","01","00","33"`), 1)
	if !bytes.Equal(readFile(t, got.out), want) {
		t.Error("copy differs from the source in more than the requested byte")
	}
}

func TestEditRejected(t *testing.T) {
	tests := []struct {
		name       string
		change     func(request map[string]any)
		wantReason patch.RejectionCode
	}{
		{name: "another source", change: func(r map[string]any) { r["source_sha256"] = strings.Repeat("0", 64) }, wantReason: patch.SourceMismatch},
		{name: "another old value", change: func(r map[string]any) { r["old"] = 49 }, wantReason: patch.OldValueMismatch},
		{name: "unknown parameter", change: func(r map[string]any) { r["parameter"] = "amp.params.nope" }, wantReason: patch.UnknownParameter},
		{name: "patch index out of range", change: func(r map[string]any) { r["patch_index"] = 2 }, wantReason: patch.PatchOutOfRange},
		{name: "value out of range", change: func(r map[string]any) { r["new"] = 121 }, wantReason: patch.ValueOutOfRange},
		{name: "unknown request version", change: func(r map[string]any) { r["schema_version"] = 2 }, wantReason: patch.InvalidRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := runEdit(t, sourceFile, requestFor(t, sourceFile, tt.change))

			assertNoCopy(t, got, tt.wantReason)
			if tt.wantReason != patch.InvalidRequest && got.report.Source.SHA256After != sourceSHA256 {
				t.Errorf("source checksum after the run = %q, want %s", got.report.Source.SHA256After, sourceSHA256)
			}
		})
	}

	t.Run("damaged source", func(t *testing.T) {
		source := filepath.Join(t.TempDir(), "A.tsl")
		writeFile(t, source, readFile(t, sourceFile)[:5000])

		assertNoCopy(t, runEdit(t, source, requestFile), patch.UnreadableSource)
	})
}

func TestEditKeepsExistingFiles(t *testing.T) {
	tests := []struct {
		name       string
		existing   string
		wantStderr string
	}{
		{name: "copy", existing: "C.tsl", wantStderr: "rejected: output_exists"},
		{name: "report", existing: "report.json", wantStderr: "write report"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			existing := filepath.Join(dir, tt.existing)
			writeFile(t, existing, []byte("keep"))

			var stdout, stderr bytes.Buffer
			code := run([]string{
				"edit", "--source", sourceFile, "--request", requestFile,
				"--out", filepath.Join(dir, "C.tsl"), "--report", filepath.Join(dir, "report.json"),
			}, &stdout, &stderr)

			if code != exitFailure {
				t.Errorf("exit code = %d, want %d", code, exitFailure)
			}
			checkOutput(t, "stderr", stderr.String(), tt.wantStderr)
			if got := readFile(t, existing); string(got) != "keep" {
				t.Errorf("existing file = %q, want it unchanged", got)
			}
			if tt.existing == "report.json" {
				assertAbsent(t, filepath.Join(dir, "C.tsl"))
				return
			}
			if r := decodeReport(t, filepath.Join(dir, "report.json")); r.Status != statusRejected || r.Experimental {
				t.Errorf("report = %+v, want a rejected one", r)
			}
		})
	}
}

// TestCreateCopyRejectsFaultyWriter covers regression R1: a writer that damages
// the copy must not lead to a published file.
func TestCreateCopyRejectsFaultyWriter(t *testing.T) {
	const unknown = `"x_new":1,`
	sourceData := bytes.ReplaceAll(readFile(t, sourceFile), []byte(`"memo":`), []byte(unknown+`"memo":`))

	tests := []struct {
		name       string
		damage     func(t *testing.T, source string, copied []byte) []byte
		wantReason patch.RejectionCode
	}{
		{
			name: "unknown field lost",
			damage: func(_ *testing.T, _ string, copied []byte) []byte {
				return bytes.Replace(copied, []byte(unknown), nil, 1)
			},
			wantReason: patch.UnexpectedDifference,
		},
		{
			name: "neighbour patch changed",
			damage: func(_ *testing.T, _ string, copied []byte) []byte {
				return bytes.Replace(copied, []byte(`["00","01","00","1E"`), []byte(`["00","01","00","1F"`), 1)
			},
			wantReason: patch.UnexpectedDifference,
		},
		{
			name:       "truncated copy",
			damage:     func(_ *testing.T, _ string, copied []byte) []byte { return copied[:len(copied)-1] },
			wantReason: patch.UnreadableCandidate,
		},
		{
			name: "source changed during the run",
			damage: func(t *testing.T, source string, copied []byte) []byte {
				writeFile(t, source, copied)
				return copied
			},
			wantReason: patch.SourceChanged,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := filepath.Join(t.TempDir(), "A.tsl")
			writeFile(t, source, sourceData)
			dir := t.TempDir()
			opts := editOptions{source: source, request: requestFor(t, source, nil), out: filepath.Join(dir, "C.tsl")}
			reports, err := createReport(filepath.Join(dir, "report.json"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { reports.Close() })
			faulty := func(data []byte, path, old, replacement string) ([]byte, error) {
				copied, err := tslfile.Replace(data, path, old, replacement)
				if err != nil {
					return nil, err
				}
				damaged := tt.damage(t, source, copied)
				if tt.wantReason != patch.SourceChanged && bytes.Equal(damaged, copied) {
					t.Fatal("the writer did not damage the copy")
				}
				return damaged, nil
			}

			r := newReport("edit")
			createCopy(opts, faulty, unconfirmed, &r, reports)

			if r.Reason == nil || r.Reason.Code != tt.wantReason {
				t.Errorf("reason = %+v, want %s", r.Reason, tt.wantReason)
			}
			if r.Status != statusRejected || r.Experimental {
				t.Errorf("status = %s, experimental = %t, want a rejected report", r.Status, r.Experimental)
			}
			assertAbsent(t, opts.out)
		})
	}
}

func TestCreateCopyMarksUnconfirmedImport(t *testing.T) {
	tests := []struct {
		name             string
		occupied         bool
		wantStatus       string
		wantExperimental bool
	}{
		{name: "published copy", wantStatus: statusAccepted, wantExperimental: true},
		{name: "refused publication", occupied: true, wantStatus: statusRejected},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			opts := editOptions{source: sourceFile, request: requestFile, out: filepath.Join(dir, "C.tsl")}
			if tt.occupied {
				writeFile(t, opts.out, []byte("keep"))
			}
			reportPath := filepath.Join(dir, "report.json")
			reports, err := createReport(reportPath)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { reports.Close() })

			r := newReport("edit")
			createCopy(opts, tslfile.Replace, unconfirmed, &r, reports)

			if r.Status != tt.wantStatus || r.Experimental != tt.wantExperimental {
				t.Errorf("status = %s, experimental = %t, want %s, %t", r.Status, r.Experimental, tt.wantStatus, tt.wantExperimental)
			}
			if saved := decodeReport(t, reportPath); !saved.Experimental {
				t.Error("the report saved before the publication has no experimental mark")
			}
		})
	}
}

func TestReportSaveReplacesPrevious(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.json")
	reports, err := createReport(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { reports.Close() })

	long := newReport("edit")
	long.reject(patch.Rejection{Code: patch.WriteFailed, Message: strings.Repeat("long ", 100)})
	if err := reports.save(long); err != nil {
		t.Fatal(err)
	}
	if err := reports.save(newReport("edit")); err != nil {
		t.Fatal(err)
	}

	if r := decodeReport(t, path); r.Status != statusAccepted || r.Reason != nil {
		t.Errorf("report = %+v, want the last saved one", r)
	}
}

func TestPrintOutcomeMarksExperimentalCopy(t *testing.T) {
	r := newReport("edit")
	r.Experimental = true

	var stdout, stderr bytes.Buffer
	if code := printOutcome(&stdout, &stderr, r, nil); code != exitOK {
		t.Errorf("exit code = %d, want %d", code, exitOK)
	}
	checkOutput(t, "stdout", stdout.String(), "experimental copy")
	checkOutput(t, "stderr", stderr.String(), "")
}

func TestDescribeHidesPaths(t *testing.T) {
	const dir = "/home/user/private"
	errs := []error{
		&fs.PathError{Op: "open", Path: dir, Err: fs.ErrNotExist},
		&os.LinkError{Op: "link", Old: dir, New: dir, Err: fs.ErrPermission},
		fmt.Errorf("publish: %w", &os.LinkError{Op: "link", Old: dir, New: dir, Err: fs.ErrPermission}),
	}

	for _, err := range errs {
		if got := describe(err); got == "" || strings.Contains(got, dir) {
			t.Errorf("describe(%T) = %q, want a message without the path", err, got)
		}
	}
}

func TestCheckCandidate(t *testing.T) {
	tests := []struct {
		name       string
		candidate  string
		before     string
		wantReason patch.RejectionCode
	}{
		{name: "copy without the change", candidate: sourceFile, before: sourceSHA256, wantReason: patch.RequestedChangeMissing},
		{name: "unreadable copy", candidate: requestFile, before: sourceSHA256, wantReason: patch.UnreadableCandidate},
		{name: "source changed", candidate: editedFile, before: editedSHA256, wantReason: patch.SourceChanged},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base, err := tslfile.Read(sourceFile)
			if err != nil {
				t.Fatal(err)
			}
			request, err := readRequest(requestFile)
			if err != nil {
				t.Fatal(err)
			}
			r := newReport("edit")
			r.Source.SHA256Before = tt.before

			checkCandidate(&r, base, sourceFile, tt.candidate, patch.Policy{Request: &request})

			if r.Reason == nil || r.Reason.Code != tt.wantReason {
				t.Errorf("reason = %+v, want %s", r.Reason, tt.wantReason)
			}
		})
	}
}

func TestEditPublishFailure(t *testing.T) {
	dir := t.TempDir()
	report := filepath.Join(dir, "report.json")

	var stdout, stderr bytes.Buffer
	code := run([]string{
		"edit", "--source", sourceFile, "--request", requestFile,
		"--out", filepath.Join(dir, "absent", "C.tsl"), "--report", report,
	}, &stdout, &stderr)

	if code != exitFailure {
		t.Errorf("exit code = %d, want %d", code, exitFailure)
	}
	checkOutput(t, "stderr", stderr.String(), "rejected: write_failed")
	if strings.Contains(stderr.String(), dir) {
		t.Errorf("stderr = %q contains a local path", stderr.String())
	}
	r := decodeReport(t, report)
	if r.Status != statusRejected || r.Reason == nil || r.Reason.Code != patch.WriteFailed {
		t.Errorf("report = %+v, want rejected with %s", r, patch.WriteFailed)
	}
	if r.Source.SHA256After != sourceSHA256 {
		t.Errorf("source checksum after the run = %q, want %s", r.Source.SHA256After, sourceSHA256)
	}
}

func TestEditUsage(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"edit", "--source", sourceFile}, &stdout, &stderr); code != exitUsage {
		t.Errorf("exit code = %d, want %d", code, exitUsage)
	}
	checkOutput(t, "stdout", stdout.String(), "")
	checkOutput(t, "stderr", stderr.String(), "--out")
}

type editRun struct {
	code           int
	stdout, stderr string
	out            string
	report         report
}

func runEdit(t *testing.T, source, request string) editRun {
	t.Helper()

	dir := t.TempDir()
	out, reportPath := filepath.Join(dir, "C.tsl"), filepath.Join(dir, "report.json")
	var stdout, stderr bytes.Buffer
	code := run([]string{"edit", "--source", source, "--request", request, "--out", out, "--report", reportPath}, &stdout, &stderr)

	return editRun{code: code, stdout: stdout.String(), stderr: stderr.String(), out: out, report: decodeReport(t, reportPath)}
}

// unconfirmed stands for a parameter whose import has not been confirmed. The
// catalog has no such parameter yet.
func unconfirmed(patch.Request) bool { return false }

func assertNoCopy(t *testing.T, got editRun, reason patch.RejectionCode) {
	t.Helper()

	if got.code != exitFailure {
		t.Errorf("exit code = %d, want %d", got.code, exitFailure)
	}
	checkOutput(t, "stderr", got.stderr, "rejected: "+string(reason))
	if got.report.Status != statusRejected || got.report.Reason == nil || got.report.Reason.Code != reason {
		t.Errorf("report = %+v, want rejected with %s", got.report, reason)
	}
	entries, err := os.ReadDir(filepath.Dir(got.out))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("directory holds %d files, want only the report", len(entries))
	}
}

// requestFor writes a request for source with an optional change.
func requestFor(t *testing.T, source string, change func(request map[string]any)) string {
	t.Helper()

	var request map[string]any
	if err := json.Unmarshal(readFile(t, requestFile), &request); err != nil {
		t.Fatal(err)
	}
	sum, err := tslfile.Checksum(source)
	if err != nil {
		t.Fatal(err)
	}
	request["source_sha256"] = sum
	if change != nil {
		change(request)
	}
	data, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "request.json")
	writeFile(t, path, data)
	return path
}

func decodeReport(t *testing.T, path string) report {
	t.Helper()

	var r report
	if err := json.Unmarshal(readFile(t, path), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func assertAbsent(t *testing.T, path string) {
	t.Helper()

	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("%s exists, want no file: %v", filepath.Base(path), err)
	}
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()

	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}
