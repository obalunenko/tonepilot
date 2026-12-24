package patch

// parameter locates an integer parameter that the file stores in one byte.
type parameter struct {
	block    string
	offset   int
	min, max int
}

// parameters lists what a request may change. The catalog is separate from the
// tool that writes the copy: the check must know the expected byte by itself.
//
// Locations and ranges come from ToneSmith Core 1.0.0. An export edited by hand
// in Tone Studio has to confirm each of them, see research.md of feature 001.
var parameters = map[string]parameter{
	"amp.params.gain": {block: "MEMORY%AMP", offset: 3, min: 0, max: 120},
}
