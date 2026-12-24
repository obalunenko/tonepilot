package patch_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/obalunenko/tonepilot/internal/adapters/tslfile"
	"github.com/obalunenko/tonepilot/internal/patch"
)

const gainPath = "/data/0/0/paramSet/MEMORY%AMP/3"

// envelope exposes the parts of a Liveset that tests rearrange. Patches stay
// raw, so everything else keeps its original text.
type envelope struct {
	Name      string              `json:"name"`
	FormatRev string              `json:"formatRev"`
	Unknown   json.RawMessage     `json:"x_file,omitempty"`
	Device    string              `json:"device"`
	Data      [][]json.RawMessage `json:"data"`
}

func TestCheckAccepts(t *testing.T) {
	source := readFixture(t, "two-patches.tsl")
	edited := readFixture(t, "two-patches-edited.tsl")
	request := gainRequest(t, source)

	tests := []struct {
		name      string
		candidate string
		policy    patch.Policy
		want      []patch.Difference
	}{
		{name: "identical files", candidate: source},
		{name: "identical re-export", candidate: source, policy: patch.Policy{Reexport: true}},
		{
			name:      "requested change",
			candidate: edited,
			policy:    patch.Policy{Request: &request},
			want: []patch.Difference{
				{Path: gainPath, Kind: patch.Changed, Old: `"32"`, New: `"33"`, Allowed: patch.Requested},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := patch.Check(parse(t, source), parse(t, tt.candidate), tt.policy)

			if got.Rejection != nil {
				t.Fatalf("Check() rejected with %+v, want accepted", *got.Rejection)
			}
			if len(got.Differences) != len(tt.want) {
				t.Fatalf("Check() differences = %+v, want %+v", got.Differences, tt.want)
			}
			for i, want := range tt.want {
				if got.Differences[i] != want {
					t.Errorf("Check() difference %d = %+v, want %+v", i, got.Differences[i], want)
				}
			}
		})
	}
}

// TestCheckRejectsDamage covers regression R1: every case holds the requested
// change and one more difference, which must block the result.
func TestCheckRejectsDamage(t *testing.T) {
	const (
		unknownInPatch    = `"x_patch":{"note":"SECRET-1"},`
		unknownInEnvelope = `"x_file":[1,null],`
		unknownBlock      = `"MEMORY%X_NEW":["01","02"],`
	)

	// The source holds unknown fields at each level.
	source := readFixture(t, "two-patches.tsl")
	source = replaceNth(t, source, `"memo":`, unknownInPatch+`"memo":`, 2)
	source = replaceNth(t, source, `"memo":`, unknownInPatch+`"memo":`, 1)
	source = replaceNth(t, source, `"device":`, unknownInEnvelope+`"device":`, 1)
	source = replaceNth(t, source, `"MEMORY%AMP":`, unknownBlock+`"MEMORY%AMP":`, 1)
	edited := setGain(t, source, "32", "33")

	tests := []struct {
		name     string
		damage   func(t *testing.T) string
		wantKind patch.DifferenceKind
		wantPath string
	}{
		{
			name:     "unknown field lost in edited patch",
			damage:   func(t *testing.T) string { return replaceNth(t, edited, unknownInPatch, "", 1) },
			wantKind: patch.Missing,
			wantPath: "/data/0/0/x_patch",
		},
		{
			name:     "unknown field lost in neighbour patch",
			damage:   func(t *testing.T) string { return replaceNth(t, edited, unknownInPatch, "", 2) },
			wantKind: patch.Missing,
			wantPath: "/data/0/1/x_patch",
		},
		{
			name:     "unknown field lost in envelope",
			damage:   func(t *testing.T) string { return replaceNth(t, edited, unknownInEnvelope, "", 1) },
			wantKind: patch.Missing,
			wantPath: "/x_file",
		},
		{
			name:     "unknown block lost",
			damage:   func(t *testing.T) string { return replaceNth(t, edited, unknownBlock, "", 1) },
			wantKind: patch.Missing,
			wantPath: "/data/0/0/paramSet/MEMORY%X_NEW",
		},
		{
			name: "field added",
			damage: func(t *testing.T) string {
				return replaceNth(t, edited, `"formatRev":`, `"a/b~c":1,"formatRev":`, 1)
			},
			wantKind: patch.Added,
			wantPath: "/a~1b~0c",
		},
		{
			name: "neighbour patch changed",
			damage: func(t *testing.T) string {
				return replaceNth(t, edited, `"MEMORY%AMP":["00","01","00","1E"`, `"MEMORY%AMP":["00","01","00","1F"`, 1)
			},
			wantKind: patch.Changed,
			wantPath: "/data/0/1/paramSet/MEMORY%AMP/3",
		},
		{
			name: "extra change in edited patch",
			damage: func(t *testing.T) string {
				return replaceNth(t, edited, `"MEMORY%AMP":["00","01","00","33","32"`, `"MEMORY%AMP":["00","01","00","33","31"`, 1)
			},
			wantKind: patch.Changed,
			wantPath: "/data/0/0/paramSet/MEMORY%AMP/4",
		},
		{
			name: "value type changed",
			damage: func(t *testing.T) string {
				return replaceNth(t, edited, `"memo":""`, `"memo":[]`, 1)
			},
			wantKind: patch.TypeChanged,
			wantPath: "/data/0/0/memo",
		},
		{
			name: "blocks reordered",
			damage: func(t *testing.T) string {
				out := replaceNth(t, edited, unknownBlock, "", 1)
				return replaceNth(t, out, `"MEMORY%COM":`, unknownBlock+`"MEMORY%COM":`, 1)
			},
			wantKind: patch.Reordered,
			wantPath: "/data/0/0/paramSet",
		},
		{
			name: "patch lost",
			damage: func(t *testing.T) string {
				return rearrange(t, edited, func(e *envelope) { e.Data[0] = e.Data[0][:1] })
			},
			wantKind: patch.LengthChanged,
			wantPath: "/data/0",
		},
		{
			name: "second list lost",
			damage: func(t *testing.T) string {
				return replaceNth(t, edited, `}],[]]`, `}]]`, 1)
			},
			wantKind: patch.LengthChanged,
			wantPath: "/data",
		},
	}

	request := gainRequest(t, source)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := patch.Check(parse(t, source), parse(t, tt.damage(t)), patch.Policy{Request: &request})

			assertRejected(t, got, patch.UnexpectedDifference, tt.wantPath)

			var unexpected []patch.Difference
			for _, d := range got.Differences {
				if d.Allowed == patch.NotAllowed {
					unexpected = append(unexpected, d)
				}
			}
			if len(unexpected) != 1 || unexpected[0].Path != tt.wantPath || unexpected[0].Kind != tt.wantKind {
				t.Errorf("unexpected differences = %+v, want one %s at %s", unexpected, tt.wantKind, tt.wantPath)
			}
			if strings.Contains(got.Rejection.Message, "SECRET") {
				t.Errorf("rejection message %q contains a field value", got.Rejection.Message)
			}
		})
	}
}

func TestCheckRejectsSwappedPatches(t *testing.T) {
	source := readFixture(t, "two-patches.tsl")
	swapped := rearrange(t, source, func(e *envelope) {
		e.Data[0][0], e.Data[0][1] = e.Data[0][1], e.Data[0][0]
	})
	request := gainRequest(t, source)

	for _, policy := range []patch.Policy{{}, {Reexport: true}, {Request: &request}} {
		got := patch.Check(parse(t, source), parse(t, swapped), policy)
		if got.Rejection == nil || got.Rejection.Code != patch.UnexpectedDifference {
			t.Errorf("Check(%+v) rejection = %+v, want %s", policy, got.Rejection, patch.UnexpectedDifference)
		}
	}
}

func TestCheckRejectsRequest(t *testing.T) {
	source := readFixture(t, "two-patches.tsl")
	edited := readFixture(t, "two-patches-edited.tsl")

	tests := []struct {
		name      string
		candidate string
		change    func(r *patch.Request)
		wantCode  patch.RejectionCode
		wantPath  string
	}{
		{name: "change is missing", candidate: source, wantCode: patch.RequestedChangeMissing, wantPath: gainPath},
		{
			name:      "another new value",
			candidate: setGain(t, source, "32", "34"),
			wantCode:  patch.UnexpectedDifference,
			wantPath:  gainPath,
		},
		{
			name:     "another source",
			change:   func(r *patch.Request) { r.SourceSHA256 = strings.Repeat("0", 64) },
			wantCode: patch.SourceMismatch,
		},
		{
			name:     "unknown parameter",
			change:   func(r *patch.Request) { r.Parameter = "amp.params.nope" },
			wantCode: patch.UnknownParameter,
		},
		{
			name:     "new value above range",
			change:   func(r *patch.Request) { r.New = 121 },
			wantCode: patch.ValueOutOfRange,
		},
		{
			name:     "new value below range",
			change:   func(r *patch.Request) { r.New = -1 },
			wantCode: patch.ValueOutOfRange,
		},
		{
			name:     "same value",
			change:   func(r *patch.Request) { r.New = r.Old },
			wantCode: patch.NoChangeRequested,
		},
		{
			name:     "patch index above range",
			change:   func(r *patch.Request) { r.PatchIndex = 2 },
			wantCode: patch.PatchOutOfRange,
		},
		{
			name:     "negative patch index",
			change:   func(r *patch.Request) { r.PatchIndex = -1 },
			wantCode: patch.PatchOutOfRange,
		},
		{
			name:     "old value differs",
			change:   func(r *patch.Request) { r.Old = 49 },
			wantCode: patch.OldValueMismatch,
			wantPath: gainPath,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := gainRequest(t, source)
			if tt.change != nil {
				tt.change(&request)
			}
			candidate := tt.candidate
			if candidate == "" {
				candidate = edited
			}

			got := patch.Check(parse(t, source), parse(t, candidate), patch.Policy{Request: &request})

			assertRejected(t, got, tt.wantCode, tt.wantPath)
		})
	}
}

func TestCheckRejectsChangeWithoutRequest(t *testing.T) {
	source := parse(t, readFixture(t, "two-patches.tsl"))
	edited := parse(t, readFixture(t, "two-patches-edited.tsl"))

	for _, policy := range []patch.Policy{{}, {Reexport: true}} {
		assertRejected(t, patch.Check(source, edited, policy), patch.UnexpectedDifference, gainPath)
	}
}

func assertRejected(t *testing.T, got patch.Result, code patch.RejectionCode, path string) {
	t.Helper()

	if got.Rejection == nil {
		t.Fatalf("Check() accepted the candidate, want rejection %s", code)
	}
	if got.Rejection.Code != code || got.Rejection.Path != path {
		t.Fatalf("Check() rejection = %+v, want code %s at %q", *got.Rejection, code, path)
	}
}

func gainRequest(t *testing.T, source string) patch.Request {
	t.Helper()

	return patch.Request{
		SourceSHA256: parse(t, source).SHA256,
		PatchIndex:   0,
		Parameter:    "amp.params.gain",
		Old:          50,
		New:          51,
	}
}

func readFixture(t *testing.T, name string) string {
	t.Helper()

	data, err := os.ReadFile("../../testdata/liveset/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func parse(t *testing.T, data string) patch.Liveset {
	t.Helper()

	liveset, err := tslfile.Parse([]byte(data))
	if err != nil {
		t.Fatalf("Parse() error: %v", err)
	}
	return liveset
}

// setGain replaces the amp gain byte of the first patch.
func setGain(t *testing.T, liveset, from, to string) string {
	t.Helper()

	const prefix = `"MEMORY%AMP":["00","01","00","`
	return replaceNth(t, liveset, prefix+from, prefix+to, 1)
}

// rearrange changes the list structure of a Liveset.
func rearrange(t *testing.T, liveset string, change func(e *envelope)) string {
	t.Helper()

	var e envelope
	if err := json.Unmarshal([]byte(liveset), &e); err != nil {
		t.Fatal(err)
	}
	change(&e)
	out, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// replaceNth replaces occurrence n of old, counted from one.
func replaceNth(t *testing.T, s, old, replacement string, n int) string {
	t.Helper()

	start := 0
	for range n {
		i := strings.Index(s[start:], old)
		if i < 0 {
			t.Fatalf("fixture has fewer than %d occurrences of %q", n, old)
		}
		start += i + len(old)
	}
	return s[:start-len(old)] + replacement + s[start:]
}
