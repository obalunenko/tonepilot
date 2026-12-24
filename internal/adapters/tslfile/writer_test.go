package tslfile

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

const gainPath = "/data/0/0/paramSet/MEMORY%AMP/3"

func TestReplace(t *testing.T) {
	source, want := readTestFile(t, fixture), readTestFile(t, "../../../testdata/liveset/two-patches-edited.tsl")
	original := bytes.Clone(source)

	got, err := Replace(source, gainPath, `"32"`, `"33"`)
	if err != nil {
		t.Fatalf("Replace() error: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Error("Replace() result differs from the edited fixture")
	}
	if !bytes.Equal(source, original) {
		t.Error("Replace() modified its input")
	}
}

// TestReplaceKeepsText uses text that a decoder and encoder would normalize.
func TestReplaceKeepsText(t *testing.T) {
	const (
		before = "{ \"a\\u002fb\" : 1.0e2,\r\n\t\"list\": [ \"3\", {\"3\": \"32\"}, \"32\" ,\"32\"], \"z/~\":\"32\" }\n"
		after  = "{ \"a\\u002fb\" : 1.0e2,\r\n\t\"list\": [ \"3\", {\"3\": \"32\"}, \"32\" ,\"33\"], \"z/~\":\"32\" }\n"
	)

	got, err := Replace([]byte(before), "/list/3", `"32"`, `"33"`)
	if err != nil {
		t.Fatalf("Replace() error: %v", err)
	}
	if string(got) != after {
		t.Errorf("Replace() = %q, want %q", got, after)
	}

	got, err = Replace([]byte(before), "/z~1~0", `"32"`, `"33"`)
	if err != nil {
		t.Fatalf("Replace() with an escaped path error: %v", err)
	}
	if want := strings.Replace(before, `"z/~":"32"`, `"z/~":"33"`, 1); string(got) != want {
		t.Errorf("Replace() with an escaped path = %q, want %q", got, want)
	}
}

func TestReplaceErrors(t *testing.T) {
	source := string(readTestFile(t, fixture))

	tests := []struct {
		name, data, path, old string
	}{
		{name: "another old value", data: source, path: gainPath, old: `"31"`},
		{name: "absent path", data: source, path: "/data/0/0/paramSet/MEMORY%AMP/99", old: `"32"`},
		{name: "path of an object", data: source, path: "/data/0/0/paramSet", old: "{"},
		{name: "damaged file", data: source[:len(source)/4], path: "/data/0/1/memo", old: `""`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := Replace([]byte(tt.data), tt.path, tt.old, `"33"`); err == nil {
				t.Errorf("Replace() returned %d bytes, want error", len(got))
			}
		})
	}
}

func readTestFile(t *testing.T, path string) []byte {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
