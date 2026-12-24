package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/obalunenko/tonepilot/internal/patch"
)

const (
	sourceFile  = "../../testdata/liveset/two-patches.tsl"
	editedFile  = "../../testdata/liveset/two-patches-edited.tsl"
	requestFile = "../../specs/001-gx1-compatibility/contracts/examples/edit-request.json"

	sourceSHA256 = "f80c09e772c0be8efb2aa25f057e408e1c87f523d0d6169d2b785b1af9bf147f"
	editedSHA256 = "e636f6431cfc5fbad74df6dd0dc8bd03b4a2b56924840edf006100f61a774b41"
)

func TestDiffAccepted(t *testing.T) {
	tests := []struct {
		name            string
		args            []string
		wantStdout      string
		wantSHA256      string
		wantDifferences int
	}{
		{
			name:       "identical re-export",
			args:       []string{"--reexport", "--base", sourceFile, "--candidate", sourceFile},
			wantStdout: "accepted: no differences",
			wantSHA256: sourceSHA256,
		},
		{
			name:            "requested change",
			args:            []string{"--request", requestFile, "--base", sourceFile, "--candidate", editedFile},
			wantStdout:      `/data/0/0/paramSet/MEMORY%AMP/3 changed "32" -> "33" (requested: amp.params.gain 50 -> 51)`,
			wantSHA256:      editedSHA256,
			wantDifferences: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := runDiff(t, tt.args...)

			if got.code != exitOK {
				t.Fatalf("exit code = %d, want %d, stderr: %s", got.code, exitOK, got.stderr)
			}
			checkOutput(t, "stdout", got.stdout, tt.wantStdout)
			checkOutput(t, "stderr", got.stderr, "")

			r := got.report
			if r.SchemaVersion != 1 || r.Command != "diff" || r.Status != "accepted" || r.RunID == "" || r.Tools["tonepilot"] == "" {
				t.Errorf("report header = %+v", r)
			}
			if r.Source.SHA256Before != sourceSHA256 || r.Source.SHA256After != sourceSHA256 || r.Result.SHA256 != tt.wantSHA256 {
				t.Errorf("report checksums = %+v, %+v", r.Source, r.Result)
			}
			if len(r.Differences) != tt.wantDifferences || r.Reason != nil {
				t.Errorf("report differences = %+v, reason = %+v", r.Differences, r.Reason)
			}
		})
	}
}

func TestDiffRejected(t *testing.T) {
	dir := t.TempDir()
	write := func(name, from, old, replacement string) string {
		t.Helper()
		data, err := os.ReadFile(from)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(data, []byte(old)) {
			t.Fatalf("%s does not contain %q", from, old)
		}
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, bytes.Replace(data, []byte(old), []byte(replacement), 1), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	secretMemo := write("memo.tsl", editedFile, `"memo":""`, `"memo":"SECRET"`)
	damaged := write("damaged.tsl", editedFile, `"paramSet":{`, `"paramSet":`)
	newVersion := write("request-v2.json", requestFile, `"schema_version": 1`, `"schema_version": 2`)

	tests := []struct {
		name       string
		args       []string
		wantReason string
	}{
		{
			name:       "change without request",
			args:       []string{"--base", sourceFile, "--candidate", editedFile},
			wantReason: "unexpected_difference",
		},
		{
			name:       "foreign field changed",
			args:       []string{"--request", requestFile, "--base", sourceFile, "--candidate", secretMemo},
			wantReason: "unexpected_difference",
		},
		{
			name:       "damaged candidate",
			args:       []string{"--base", sourceFile, "--candidate", damaged},
			wantReason: "unreadable_candidate",
		},
		{
			name:       "damaged source",
			args:       []string{"--base", damaged, "--candidate", sourceFile},
			wantReason: "unreadable_source",
		},
		{
			name:       "unknown request version",
			args:       []string{"--request", newVersion, "--base", sourceFile, "--candidate", editedFile},
			wantReason: "invalid_request",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := runDiff(t, tt.args...)

			if got.code != exitFailure {
				t.Fatalf("exit code = %d, want %d", got.code, exitFailure)
			}
			checkOutput(t, "stderr", got.stderr, "rejected: "+tt.wantReason)
			if got.report.Status != "rejected" || got.report.Reason == nil || string(got.report.Reason.Code) != tt.wantReason {
				t.Fatalf("report = %+v, want rejected with %s", got.report, tt.wantReason)
			}

			reason := got.report.Reason.Message + got.report.Reason.Path
			if strings.Contains(got.stdout+got.stderr+reason, "SECRET") {
				t.Error("console output or reason contains the value of a foreign field")
			}
			if strings.Contains(got.stdout+got.stderr+reason, dir) {
				t.Error("console output or reason contains a local path")
			}
		})
	}
}

// TestDiffLimitsConsole checks that a long list is cut on the console only.
func TestDiffLimitsConsole(t *testing.T) {
	candidate := filepath.Join(t.TempDir(), "C.tsl")
	writeFile(t, candidate, bytes.ReplaceAll(readFile(t, sourceFile), []byte(`"00"`), []byte(`"7F"`)))

	got := runDiff(t, "--base", sourceFile, "--candidate", candidate)

	total := len(got.report.Differences)
	if total <= maxPrinted {
		t.Fatalf("report holds %d differences, want more than %d", total, maxPrinted)
	}
	lines := strings.Split(strings.TrimSpace(got.stdout), "\n")
	if len(lines) != maxPrinted+1 {
		t.Errorf("stdout has %d lines, want %d differences and a summary", len(lines), maxPrinted)
	}
	checkOutput(t, "stdout", got.stdout, fmt.Sprintf("%d more in the report", total-maxPrinted))
	if got.report.Reason == nil || got.report.Reason.Path != got.report.Differences[0].Path {
		t.Errorf("reason = %+v, want the first difference", got.report.Reason)
	}
}

func TestRecheckSource(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		before     string
		wantStatus string
	}{
		{name: "unchanged", path: sourceFile, before: sourceSHA256, wantStatus: statusAccepted},
		{name: "changed", path: sourceFile, before: editedSHA256, wantStatus: statusRejected},
		{name: "removed", path: filepath.Join(t.TempDir(), "absent.tsl"), before: sourceSHA256, wantStatus: statusRejected},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newReport("diff")
			r.Source.SHA256Before = tt.before
			recheckSource(tt.path, &r)

			if r.Status != tt.wantStatus {
				t.Errorf("status = %s, want %s", r.Status, tt.wantStatus)
			}
			if tt.wantStatus == statusRejected && r.Reason.Code != patch.SourceChanged {
				t.Errorf("reason = %+v, want %s", r.Reason, patch.SourceChanged)
			}
		})
	}
}

func TestDiffKeepsExistingReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.json")
	if err := os.WriteFile(path, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"diff", "--base", sourceFile, "--candidate", sourceFile, "--report", path}, &stdout, &stderr)

	if code != exitFailure {
		t.Errorf("exit code = %d, want %d", code, exitFailure)
	}
	checkOutput(t, "stdout", stdout.String(), "")
	checkOutput(t, "stderr", stderr.String(), "report")
	if data, err := os.ReadFile(path); err != nil || string(data) != "keep" {
		t.Errorf("existing report = %q, %v, want it unchanged", data, err)
	}
}

func TestDiffUsage(t *testing.T) {
	report := filepath.Join(t.TempDir(), "report.json")

	tests := []struct {
		name       string
		args       []string
		wantStderr string
	}{
		{name: "no flags", wantStderr: "--base"},
		{name: "no report", args: []string{"--base", sourceFile, "--candidate", sourceFile}, wantStderr: "--report"},
		{name: "unknown flag", args: []string{"--force"}, wantStderr: "force"},
		{
			name:       "extra argument",
			args:       []string{"--base", sourceFile, "--candidate", sourceFile, "--report", report, "extra"},
			wantStderr: "extra",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(append([]string{"diff"}, tt.args...), &stdout, &stderr); code != exitUsage {
				t.Errorf("exit code = %d, want %d", code, exitUsage)
			}
			checkOutput(t, "stdout", stdout.String(), "")
			checkOutput(t, "stderr", stderr.String(), tt.wantStderr)
		})
	}
	if _, err := os.Stat(report); !os.IsNotExist(err) {
		t.Errorf("report exists after a usage error: %v", err)
	}
}

type diffRun struct {
	code           int
	stdout, stderr string
	report         report
}

// runDiff runs the diff command with a new report path and decodes the report.
func runDiff(t *testing.T, args ...string) diffRun {
	t.Helper()

	path := filepath.Join(t.TempDir(), "report.json")
	var stdout, stderr bytes.Buffer
	code := run(append([]string{"diff", "--report", path}, args...), &stdout, &stderr)

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("no report, exit code %d, stderr: %s", code, stderr.String())
	}
	got := diffRun{code: code, stdout: stdout.String(), stderr: stderr.String()}
	if err := json.Unmarshal(data, &got.report); err != nil {
		t.Fatal(err)
	}
	return got
}
