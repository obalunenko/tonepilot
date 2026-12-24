package tslfile

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"slices"
)

// Replace returns a copy of data in which the scalar at path, a JSON Pointer,
// has the text replacement instead of old. All other bytes stay as they are.
//
// Replace finds the value on its own instead of using the tree built by Parse,
// so that a mistake here shows up when the copy is parsed and compared.
func Replace(data []byte, path, old, replacement string) ([]byte, error) {
	dec := jsontext.NewDecoder(bytes.NewReader(data))
	for {
		token, err := dec.ReadToken()
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("replace value: no value at %s", path)
		}
		if err != nil {
			return nil, fmt.Errorf("replace value: %w", err)
		}
		if isMemberName(dec) || string(dec.StackPointer()) != path {
			continue
		}

		end := int(dec.InputOffset())
		start := end - len(old)
		if kind := token.Kind(); kind == '{' || kind == '[' || start < 0 || string(data[start:end]) != old {
			return nil, fmt.Errorf("replace value: %s does not hold the expected scalar", path)
		}
		return slices.Concat(data[:start], []byte(replacement), data[end:]), nil
	}
}

// isMemberName reports whether the last token was an object member name, which
// has the same path as the member value.
func isMemberName(dec *jsontext.Decoder) bool {
	kind, length := dec.StackIndex(dec.StackDepth())
	return kind == '{' && length%2 == 1
}
