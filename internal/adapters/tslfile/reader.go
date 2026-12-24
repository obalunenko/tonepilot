// Package tslfile reads Liveset files without the tool that writes them.
package tslfile

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/obalunenko/tonepilot/internal/patch"
)

// maxFileSize is far above a Liveset of 200 patches, which takes about 1 MiB.
const maxFileSize = 16 << 20

// Read reads a Liveset file and checks its outer structure.
func Read(path string) (patch.Liveset, error) {
	data, err := ReadFile(path)
	if err != nil {
		return patch.Liveset{}, err
	}
	return Parse(data)
}

// Checksum returns the SHA-256 checksum of a Liveset file in lower-case hex.
func Checksum(path string) (string, error) {
	data, err := ReadFile(path)
	if err != nil {
		return "", err
	}
	return checksum(data), nil
}

// ReadFile returns the content of a Liveset file without decoding it.
func ReadFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxFileSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxFileSize {
		return nil, fmt.Errorf("file is larger than %d bytes", maxFileSize)
	}
	return data, nil
}

func checksum(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Parse decodes a Liveset and checks its outer structure. Unknown fields are
// kept. Errors do not contain values from the file.
func Parse(data []byte) (patch.Liveset, error) {
	// The decoder refuses duplicate names and invalid UTF-8, which would make
	// two different files look equal.
	dec := jsontext.NewDecoder(bytes.NewReader(data))
	root, err := decodeValue(dec)
	if err != nil {
		return patch.Liveset{}, fmt.Errorf("decode Liveset: %w", err)
	}
	if _, err := dec.ReadToken(); !errors.Is(err, io.EOF) {
		return patch.Liveset{}, errors.New("decode Liveset: unexpected data after the document")
	}
	if err := checkStructure(root); err != nil {
		return patch.Liveset{}, fmt.Errorf("unknown Liveset structure: %w", err)
	}
	return patch.Liveset{SHA256: checksum(data), Root: root}, nil
}

func decodeValue(dec *jsontext.Decoder) (patch.Value, error) {
	switch dec.PeekKind() {
	case '{':
		return decodeObject(dec)
	case '[':
		return decodeArray(dec)
	default:
		literal, err := dec.ReadValue()
		if err != nil {
			return patch.Value{}, err
		}
		return patch.Value{Kind: patch.Scalar, Literal: string(literal)}, nil
	}
}

func decodeObject(dec *jsontext.Decoder) (patch.Value, error) {
	if _, err := dec.ReadToken(); err != nil {
		return patch.Value{}, err
	}
	object := patch.Value{Kind: patch.Object}
	for dec.PeekKind() != '}' {
		token, err := dec.ReadToken()
		if err != nil {
			return patch.Value{}, err
		}
		name := token.String() // the token is valid only until the next read
		value, err := decodeValue(dec)
		if err != nil {
			return patch.Value{}, err
		}
		object.Members = append(object.Members, patch.Member{Name: name, Value: value})
	}
	_, err := dec.ReadToken()
	return object, err
}

func decodeArray(dec *jsontext.Decoder) (patch.Value, error) {
	if _, err := dec.ReadToken(); err != nil {
		return patch.Value{}, err
	}
	array := patch.Value{Kind: patch.Array}
	for dec.PeekKind() != ']' {
		value, err := decodeValue(dec)
		if err != nil {
			return patch.Value{}, err
		}
		array.Elements = append(array.Elements, value)
	}
	_, err := dec.ReadToken()
	return array, err
}

// checkStructure accepts only the outer structure seen in a real export.
func checkStructure(root patch.Value) error {
	for _, want := range []struct{ name, literal string }{
		{name: "device", literal: `"GX-1"`},
		{name: "formatRev", literal: `"0000"`},
	} {
		if v, ok := root.Member(want.name); !ok || v.Literal != want.literal {
			return fmt.Errorf("%s is not %s", want.name, want.literal)
		}
	}

	data, _ := root.Member("data")
	if len(data.Elements) == 0 || len(data.Elements[0].Elements) == 0 {
		return errors.New("data has no patches")
	}
	for i, p := range data.Elements[0].Elements {
		if paramSet, ok := p.Member("paramSet"); !ok || paramSet.Kind != patch.Object {
			return fmt.Errorf("patch %d has no paramSet", i)
		}
	}
	return nil
}
