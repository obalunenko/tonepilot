package tslfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixture = "../../../testdata/liveset/two-patches.tsl"

func TestRead(t *testing.T) {
	const wantSHA256 = "f80c09e772c0be8efb2aa25f057e408e1c87f523d0d6169d2b785b1af9bf147f"

	got, err := Read(fixture)
	if err != nil {
		t.Fatalf("Read() error: %v", err)
	}
	if got.SHA256 != wantSHA256 {
		t.Errorf("Read() checksum = %s, want %s", got.SHA256, wantSHA256)
	}

	sum, err := Checksum(fixture)
	if err != nil {
		t.Fatalf("Checksum() error: %v", err)
	}
	if sum != wantSHA256 {
		t.Errorf("Checksum() = %s, want %s", sum, wantSHA256)
	}
}

func TestParseErrors(t *testing.T) {
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	valid := string(data)
	replace := func(old, replacement string) string {
		if !strings.Contains(valid, old) {
			t.Fatalf("fixture does not contain %q", old)
		}
		return strings.Replace(valid, old, replacement, 1)
	}

	tests := []struct {
		name string
		data string
	}{
		{name: "empty file", data: ""},
		{name: "truncated file", data: valid[:len(valid)/2]},
		{name: "not JSON", data: "RIFF....WAVE"},
		{name: "trailing data", data: valid + "{}"},
		{name: "invalid UTF-8", data: replace(`"memo":""`, "\"memo\":\"\xff\"")},
		{name: "duplicate field", data: replace(`"device":`, `"name":"again","device":`)},
		{name: "not an object", data: "[]"},
		{name: "another device", data: replace(`"GX-1"`, `"GX-100"`)},
		{name: "another format revision", data: replace(`"formatRev":"0000"`, `"formatRev":"0001"`)},
		{name: "no data", data: `{"name":"x","formatRev":"0000","device":"GX-1"}`},
		{name: "no patches", data: `{"name":"x","formatRev":"0000","device":"GX-1","data":[[],[]]}`},
		{name: "patch without paramSet", data: replace(`"paramSet":`, `"params":`)},
		{name: "patch is not an object", data: `{"name":"x","formatRev":"0000","device":"GX-1","data":[["x"],[]]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Parse([]byte(tt.data)); err == nil {
				t.Error("Parse() succeeded, want error")
			}
		})
	}
}

// TestParseErrorIsStable checks that a file with several problems is always
// refused for the same reason.
func TestParseErrorIsStable(t *testing.T) {
	const doc = `{"name":"x","formatRev":"0001","device":"GX-100","data":[[],[]]}`

	for range 20 {
		_, err := Parse([]byte(doc))
		if err == nil {
			t.Fatal("Parse() succeeded, want error")
		}
		if want := "device is not"; !strings.Contains(err.Error(), want) {
			t.Fatalf("Parse() error = %q, want substring %q", err, want)
		}
	}
}

func TestReadErrors(t *testing.T) {
	large := filepath.Join(t.TempDir(), "large.tsl")
	if err := os.WriteFile(large, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(large, maxFileSize+1); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		path    string
		wantErr string
	}{
		{name: "file above limit", path: large, wantErr: "larger than"},
		{name: "absent file", path: filepath.Join(t.TempDir(), "absent.tsl"), wantErr: "no such file"},
		{name: "directory", path: t.TempDir(), wantErr: "is a directory"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Read(tt.path)
			if err == nil {
				t.Fatal("Read() succeeded, want error")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Read() error = %q, want substring %q", err, tt.wantErr)
			}
		})
	}
}
