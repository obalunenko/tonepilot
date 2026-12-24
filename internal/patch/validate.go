package patch

import "fmt"

// RejectionCode identifies the cause of a refusal.
type RejectionCode string

// Causes of a refusal, as named in report.schema.json.
const (
	InvalidRequest         RejectionCode = "invalid_request"
	UnreadableSource       RejectionCode = "unreadable_source"
	UnreadableCandidate    RejectionCode = "unreadable_candidate"
	SourceMismatch         RejectionCode = "source_mismatch"
	SourceChanged          RejectionCode = "source_changed"
	UnknownParameter       RejectionCode = "unknown_parameter"
	ValueOutOfRange        RejectionCode = "value_out_of_range"
	NoChangeRequested      RejectionCode = "no_change_requested"
	PatchOutOfRange        RejectionCode = "patch_out_of_range"
	OldValueMismatch       RejectionCode = "old_value_mismatch"
	RequestedChangeMissing RejectionCode = "requested_change_missing"
	UnexpectedDifference   RejectionCode = "unexpected_difference"
	OutputExists           RejectionCode = "output_exists"
	WriteFailed            RejectionCode = "write_failed"
)

// Rejection explains a refusal. It never holds values of unrelated fields.
type Rejection struct {
	Code    RejectionCode
	Message string
	Path    string // JSON Pointer, if the cause is a field
}

// Policy says which differences are allowed. The zero Policy allows none.
type Policy struct {
	Request  *Request // the change that must be present
	Reexport bool     // the candidate was saved by Tone Studio
}

// Result is the outcome of a check. A nil Rejection means accepted.
type Result struct {
	Differences []Difference
	Rejection   *Rejection
}

// Check compares two complete Livesets and refuses the candidate if any
// difference is not covered by the policy or the requested change is absent.
func Check(base, candidate Liveset, policy Policy) Result {
	var volatile map[string]bool
	if policy.Reexport {
		volatile = volatilePaths
	}
	return check(base, candidate, policy.Request, volatile)
}

func check(base, candidate Liveset, request *Request, volatile map[string]bool) Result {
	result := Result{Differences: Diff(base.Root, candidate.Root)}

	var expected Difference
	if request != nil {
		var rejection *Rejection
		if expected, rejection = request.Change(base); rejection != nil {
			result.Rejection = rejection
			return result
		}
	}

	found := false
	for i := range result.Differences {
		d := &result.Differences[i]
		switch {
		case request != nil && *d == expected:
			d.Allowed = Requested
			found = true
		case d.Kind == Changed && volatile[d.Path]:
			d.Allowed = Volatile
		case result.Rejection == nil:
			result.Rejection = &Rejection{
				Code:    UnexpectedDifference,
				Message: "the candidate differs from the source in a field that must not change",
				Path:    d.Path,
			}
		}
	}

	if request != nil && !found && result.Rejection == nil {
		result.Rejection = &Rejection{
			Code:    RequestedChangeMissing,
			Message: "the candidate does not contain the requested change",
			Path:    expected.Path,
		}
	}
	return result
}

// Change returns the only difference that the request permits, or the reason why
// the request does not apply to base.
func (r Request) Change(base Liveset) (Difference, *Rejection) {
	if r.SourceSHA256 != base.SHA256 {
		return Difference{}, &Rejection{Code: SourceMismatch, Message: "the request was made for another source file"}
	}

	p, ok := parameters[r.Parameter]
	if !ok {
		return Difference{}, &Rejection{Code: UnknownParameter, Message: "the parameter is not in the catalog"}
	}
	if r.New < p.min || r.New > p.max {
		return Difference{}, &Rejection{
			Code:    ValueOutOfRange,
			Message: fmt.Sprintf("the new value must be from %d to %d", p.min, p.max),
		}
	}
	if r.New == r.Old {
		return Difference{}, &Rejection{Code: NoChangeRequested, Message: "the old and new values are equal"}
	}

	patches := base.patches()
	if r.PatchIndex < 0 || r.PatchIndex >= len(patches) {
		return Difference{}, &Rejection{
			Code:    PatchOutOfRange,
			Message: fmt.Sprintf("the source has %d patches, patch_index starts at 0", len(patches)),
		}
	}

	expected := Difference{
		Path: fmt.Sprintf("/data/0/%d/paramSet/%s/%d", r.PatchIndex, p.block, p.offset),
		Kind: Changed,
		Old:  byteLiteral(r.Old),
		New:  byteLiteral(r.New),
	}
	paramSet, _ := patches[r.PatchIndex].Member("paramSet")
	block, _ := paramSet.Member(p.block)
	if p.offset >= len(block.Elements) || block.Elements[p.offset].Literal != expected.Old {
		return Difference{}, &Rejection{
			Code:    OldValueMismatch,
			Message: "the source does not hold the old value from the request",
			Path:    expected.Path,
		}
	}
	return expected, nil
}

// byteLiteral returns the JSON text that a Liveset uses for a byte.
func byteLiteral(v int) string {
	return fmt.Sprintf(`"%02X"`, v)
}
