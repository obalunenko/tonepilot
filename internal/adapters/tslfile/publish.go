package tslfile

import (
	"errors"
	"os"
	"path/filepath"
)

// Publish makes data available as a new file at path. It writes a temporary
// file in the same directory, passes its name to verify and gives it the final
// name only if verify succeeds. An existing file is never replaced: the error
// is then fs.ErrExist.
func Publish(path string, data []byte, verify func(temporary string) error) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".tonepilot-*.tmp")
	if err != nil {
		return err
	}
	// A leftover is harmless, because its name is not that of a Liveset.
	defer os.Remove(f.Name())

	_, err = f.Write(data)
	if err := errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	if err := verify(f.Name()); err != nil {
		return err
	}
	// Unlike a rename, a link fails if the destination exists.
	return os.Link(f.Name(), path)
}
