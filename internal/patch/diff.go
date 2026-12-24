package patch

import (
	"strconv"
	"strings"
)

// DifferenceKind says how two values differ.
type DifferenceKind string

// Kinds of differences, as named in report.schema.json.
const (
	Changed       DifferenceKind = "changed"
	TypeChanged   DifferenceKind = "type"
	Missing       DifferenceKind = "missing"
	Added         DifferenceKind = "added"
	Reordered     DifferenceKind = "reordered"
	LengthChanged DifferenceKind = "length"
)

// Allowance says why a difference is allowed.
type Allowance string

// Reasons to allow a difference, as named in report.schema.json.
const (
	NotAllowed Allowance = ""
	Requested  Allowance = "requested"
	Volatile   Allowance = "volatile"
)

// Difference is one difference between two documents.
type Difference struct {
	Path     string // JSON Pointer
	Kind     DifferenceKind
	Old, New string // JSON text of the scalars, for kind Changed only
	Allowed  Allowance
}

// Diff returns all differences between two values in document order.
func Diff(base, candidate Value) []Difference {
	return appendDifferences(nil, "", base, candidate)
}

func appendDifferences(diffs []Difference, path string, base, candidate Value) []Difference {
	if base.Kind != candidate.Kind {
		return append(diffs, Difference{Path: path, Kind: TypeChanged})
	}

	switch base.Kind {
	case Object:
		return appendObjectDifferences(diffs, path, base.Members, candidate.Members)
	case Array:
		if len(base.Elements) != len(candidate.Elements) {
			diffs = append(diffs, Difference{Path: path, Kind: LengthChanged})
		}
		for i := range min(len(base.Elements), len(candidate.Elements)) {
			diffs = appendDifferences(diffs, path+"/"+strconv.Itoa(i), base.Elements[i], candidate.Elements[i])
		}
		return diffs
	default:
		if base.Literal != candidate.Literal {
			diffs = append(diffs, Difference{Path: path, Kind: Changed, Old: base.Literal, New: candidate.Literal})
		}
		return diffs
	}
}

func appendObjectDifferences(diffs []Difference, path string, base, candidate []Member) []Difference {
	position := make(map[string]int, len(candidate))
	for i, m := range candidate {
		position[m.Name] = i
	}

	reordered := false
	last := -1
	common := make(map[string]bool, len(base))
	for _, m := range base {
		i, ok := position[m.Name]
		if !ok {
			diffs = append(diffs, Difference{Path: memberPath(path, m.Name), Kind: Missing})
			continue
		}
		common[m.Name] = true
		reordered = reordered || i < last
		last = i
		diffs = appendDifferences(diffs, memberPath(path, m.Name), m.Value, candidate[i].Value)
	}
	for _, m := range candidate {
		if !common[m.Name] {
			diffs = append(diffs, Difference{Path: memberPath(path, m.Name), Kind: Added})
		}
	}
	if reordered {
		diffs = append(diffs, Difference{Path: path, Kind: Reordered})
	}
	return diffs
}

var pointerEscaper = strings.NewReplacer("~", "~0", "/", "~1")

func memberPath(path, name string) string {
	return path + "/" + pointerEscaper.Replace(name)
}
