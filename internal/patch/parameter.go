package patch

// parameter locates an integer parameter that the file stores in one byte.
type parameter struct {
	block           string
	offset          int
	min, max        int
	importConfirmed bool // Tone Studio has imported a copy with this change
}

// parameters lists what a request may change.
//
// Locations and ranges come from ToneSmith Core 1.0.0. An export edited by hand
// in Tone Studio has to confirm the location of each entry before it is added,
// see research.md of feature 001. Ranges are not confirmed that way.
var parameters = map[string]parameter{
	"amp.params.gain": {block: "MEMORY%AMP", offset: 3, min: 0, max: 120, importConfirmed: true},
}

// ImportConfirmed reports whether a copy with a change of this parameter has
// been imported into Tone Studio and exported back without losses. Copies with
// other parameters are experimental.
func (r Request) ImportConfirmed() bool {
	return parameters[r.Parameter].importConfirmed
}
