package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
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

// write saves the report under a new path and never replaces a file.
func (r report) write(path string) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(append(data, '\n'))
	if err = errors.Join(err, f.Close()); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}

func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "unknown"
}
