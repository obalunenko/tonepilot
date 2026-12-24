package patch

// parameter locates an integer parameter that the file stores in one byte.
type parameter struct {
	block    string
	offset   int
	min, max int
}

// parameters lists what a request may change.
//
// Locations and ranges come from ToneSmith Core 1.0.0. An export edited by hand
// in Tone Studio has to confirm the location of each entry before it is added,
// see research.md of feature 001. Ranges are not confirmed that way.
var parameters = map[string]parameter{
	"amp.params.gain": {block: "MEMORY%AMP", offset: 3, min: 0, max: 120},
}
