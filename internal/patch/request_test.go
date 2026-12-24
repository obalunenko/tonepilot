package patch_test

import (
	"os"
	"strings"
	"testing"

	"github.com/obalunenko/tonepilot/internal/patch"
)

func TestParseRequestExample(t *testing.T) {
	got, err := patch.ParseRequest(readExampleRequest(t))
	if err != nil {
		t.Fatalf("ParseRequest() error: %v", err)
	}
	if want := gainRequest(t, readFixture(t, "two-patches.tsl")); got != want {
		t.Errorf("ParseRequest() = %+v, want %+v", got, want)
	}
}

func TestParseRequestErrors(t *testing.T) {
	example := string(readExampleRequest(t))

	tests := []struct {
		name     string
		old, new string
		wantErr  string
	}{
		{name: "unknown schema version", old: `"schema_version": 1`, new: `"schema_version": 2`, wantErr: "schema_version 2"},
		{name: "no schema version", old: `"schema_version": 1,`, wantErr: "schema_version"},
		{name: "no patch index", old: `"patch_index": 0,`, wantErr: "patch_index"},
		{name: "no old value", old: `"old": 50,`, wantErr: "old"},
		{name: "unknown field", old: `"patch_index"`, new: `"extra": 1, "patch_index"`, wantErr: "extra"},
		{name: "duplicate field", old: `"new": 51`, new: `"new": 51, "new": 52`, wantErr: "duplicate"},
		{name: "fractional value", old: `"new": 51`, new: `"new": 51.5`, wantErr: "new"},
		{name: "unsupported type", old: `"integer"`, new: `"string"`, wantErr: "type"},
		{name: "malformed checksum", old: `"source_sha256": "f80c`, new: `"source_sha256": "F80C`, wantErr: "source_sha256"},
		{name: "truncated", old: "51\n}", new: "51", wantErr: "EOF"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := patch.ParseRequest([]byte(replaceNth(t, example, tt.old, tt.new, 1)))
			if err == nil {
				t.Fatal("ParseRequest() succeeded, want error")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("ParseRequest() error = %q, want substring %q", err, tt.wantErr)
			}
		})
	}
}

func readExampleRequest(t *testing.T) []byte {
	t.Helper()

	data, err := os.ReadFile("../../specs/001-gx1-compatibility/contracts/examples/edit-request.json")
	if err != nil {
		t.Fatal(err)
	}
	return data
}
