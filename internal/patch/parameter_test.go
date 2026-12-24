package patch

import "testing"

// TestImportConfirmed pins the parameters whose copies are not experimental. A
// new entry needs a successful import into Tone Studio, recorded in research.md
// of feature 001.
func TestImportConfirmed(t *testing.T) {
	confirmed := map[string]bool{"amp.params.gain": true}

	for name := range parameters {
		if got := (Request{Parameter: name}).ImportConfirmed(); got != confirmed[name] {
			t.Errorf("ImportConfirmed() of %s = %t, want %t", name, got, confirmed[name])
		}
	}
	if (Request{Parameter: "amp.params.nope"}).ImportConfirmed() {
		t.Error("ImportConfirmed() of an unknown parameter = true, want false")
	}
}
