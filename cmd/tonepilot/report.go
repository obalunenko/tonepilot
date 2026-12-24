package main

import (
	"crypto/rand"
	"encoding/json"
	"os"
	"runtime"
	"runtime/debug"

	"github.com/obalunenko/tonepilot/internal/patch"
)

const (
	reportSchemaVersion = 1

	statusAccepted = "accepted"
	statusRejected = "rejected"
)

// report follows report.schema.json.
type report struct {
	SchemaVersion int                `json:"schema_version"`
	RunID         string             `json:"run_id"`
	Command       string             `json:"command"`
	Status        string             `json:"status"`
	Source        reportSource       `json:"source"`
	Result        reportResult       `json:"result"`
	Tools         map[string]string  `json:"tools"`
	Experimental  bool               `json:"experimental,omitempty"` // a copy exists, its import is not confirmed
	Differences   []reportDifference `json:"differences"`
	Reason        *reportReason      `json:"reason,omitempty"`
}

type reportSource struct {
	SHA256Before string `json:"sha256_before,omitempty"`
	SHA256After  string `json:"sha256_after,omitempty"`
}

type reportResult struct {
	SHA256 string `json:"sha256,omitempty"`
}

type reportDifference struct {
	Path      string               `json:"path"`
	Kind      patch.DifferenceKind `json:"kind"`
	Old       json.RawMessage      `json:"old,omitempty"`
	New       json.RawMessage      `json:"new,omitempty"`
	AllowedAs patch.Allowance      `json:"allowed_as,omitempty"`
}

type reportReason struct {
	Code    patch.RejectionCode `json:"code"`
	Message string              `json:"message"`
	Path    string              `json:"path,omitempty"`
}

func newReport(command string) report {
	return report{
		SchemaVersion: reportSchemaVersion,
		RunID:         rand.Text(),
		Command:       command,
		Status:        statusAccepted,
		Tools:         map[string]string{"tonepilot": version(), "go": runtime.Version()},
		Differences:   []reportDifference{},
	}
}

func (r *report) reject(rejection patch.Rejection) {
	r.Status = statusRejected
	r.Experimental = false
	r.Reason = &reportReason{Code: rejection.Code, Message: rejection.Message, Path: rejection.Path}
}

func (r *report) addResult(result patch.Result) {
	for _, d := range result.Differences {
		r.Differences = append(r.Differences, reportDifference{
			Path:      d.Path,
			Kind:      d.Kind,
			Old:       json.RawMessage(d.Old),
			New:       json.RawMessage(d.New),
			AllowedAs: d.Allowed,
		})
	}
	if result.Rejection != nil {
		r.reject(*result.Rejection)
	}
}

// reportFile is a new file reserved for one report.
type reportFile struct {
	*os.File
}

// createReport reserves path before any work starts and never replaces a file.
func createReport(path string) (reportFile, error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	return reportFile{f}, err
}

// save writes the report and replaces the previously saved one.
func (f reportFile) save(r report) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := f.Truncate(0); err != nil {
		return err
	}
	if _, err := f.WriteAt(append(data, '\n'), 0); err != nil {
		return err
	}
	return f.Sync()
}

func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "unknown"
}
