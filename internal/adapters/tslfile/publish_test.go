package tslfile

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestPublish(t *testing.T) {
	path := filepath.Join(t.TempDir(), "C.tsl")

	verified := false
	err := Publish(path, []byte("copy"), func(temporary string) error {
		verified = true
		if data := readTestFile(t, temporary); string(data) != "copy" {
			t.Errorf("verified file = %q, want %q", data, "copy")
		}
		if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("destination exists before verification: %v", err)
		}
		return nil
	})

	if err != nil {
		t.Fatalf("Publish() error: %v", err)
	}
	if !verified {
		t.Error("Publish() did not verify the file")
	}
	if data := readTestFile(t, path); string(data) != "copy" {
		t.Errorf("published file = %q, want %q", data, "copy")
	}
	assertFiles(t, filepath.Dir(path), "C.tsl")
}

func TestPublishVerificationFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "C.tsl")
	errRefused := errors.New("refused")

	err := Publish(path, []byte("copy"), func(string) error { return errRefused })

	if !errors.Is(err, errRefused) {
		t.Errorf("Publish() error = %v, want %v", err, errRefused)
	}
	assertFiles(t, filepath.Dir(path))
}

// TestPublishKeepsExistingFile also covers a file that appears while the copy
// is being verified.
func TestPublishKeepsExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "C.tsl")

	err := Publish(path, []byte("copy"), func(string) error {
		return os.WriteFile(path, []byte("keep"), 0o600)
	})

	if !errors.Is(err, fs.ErrExist) {
		t.Errorf("Publish() error = %v, want %v", err, fs.ErrExist)
	}
	if data := readTestFile(t, path); string(data) != "keep" {
		t.Errorf("existing file = %q, want it unchanged", data)
	}
	assertFiles(t, filepath.Dir(path), "C.tsl")
}

func TestPublishNoDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "absent", "C.tsl")

	err := Publish(path, []byte("copy"), func(string) error {
		t.Error("verification runs without a written file")
		return nil
	})

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Publish() error = %v, want %v", err, fs.ErrNotExist)
	}
}

func assertFiles(t *testing.T, dir string, want ...string) {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if len(got) != len(want) {
		t.Fatalf("files in the directory = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("files in the directory = %q, want %q", got, want)
		}
	}
}
