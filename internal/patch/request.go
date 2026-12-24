package patch

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"regexp"
)

const requestSchemaVersion = 1

var sha256Pattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// Request asks for one parameter change in one patch.
type Request struct {
	SourceSHA256 string // the only file the request applies to
	PatchIndex   int    // zero-based
	Parameter    string // name in the parameter catalog
	Old, New     int
}

// ParseRequest decodes a request that follows edit-request.schema.json.
func ParseRequest(data []byte) (Request, error) {
	// Pointers tell an absent field from a zero value.
	var doc struct {
		SchemaVersion *int    `json:"schema_version"`
		SourceSHA256  *string `json:"source_sha256"`
		PatchIndex    *int    `json:"patch_index"`
		Parameter     *string `json:"parameter"`
		Type          *string `json:"type"`
		Old           *int    `json:"old"`
		New           *int    `json:"new"`
	}
	if err := json.Unmarshal(data, &doc, json.RejectUnknownMembers(true)); err != nil {
		return Request{}, fmt.Errorf("decode request: %w", err)
	}

	switch {
	case doc.SchemaVersion == nil:
		return Request{}, errors.New("schema_version is required")
	case *doc.SchemaVersion != requestSchemaVersion:
		return Request{}, fmt.Errorf("schema_version %d is not supported, want %d", *doc.SchemaVersion, requestSchemaVersion)
	case doc.SourceSHA256 == nil || !sha256Pattern.MatchString(*doc.SourceSHA256):
		return Request{}, errors.New("source_sha256 must be 64 lower-case hex digits")
	case doc.PatchIndex == nil:
		return Request{}, errors.New("patch_index is required")
	case doc.Parameter == nil:
		return Request{}, errors.New("parameter is required")
	case doc.Type == nil || *doc.Type != "integer":
		return Request{}, errors.New(`type must be "integer"`)
	case doc.Old == nil || doc.New == nil:
		return Request{}, errors.New("old and new are required")
	}

	return Request{
		SourceSHA256: *doc.SourceSHA256,
		PatchIndex:   *doc.PatchIndex,
		Parameter:    *doc.Parameter,
		Old:          *doc.Old,
		New:          *doc.New,
	}, nil
}
