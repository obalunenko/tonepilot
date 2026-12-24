package patch

import "testing"

// TestVolatilePathsPinned fails when the list changes. Every new entry needs an
// explanation in specs/001-gx1-compatibility/research.md and in this test.
func TestVolatilePathsPinned(t *testing.T) {
	if len(volatilePaths) != 0 {
		t.Errorf("volatilePaths = %v, want none: two exports of one Liveset are byte-identical", volatilePaths)
	}
}

func TestCheckVolatile(t *testing.T) {
	object := func(name, literal string) Liveset {
		return Liveset{Root: Value{Kind: Object, Members: []Member{
			{Name: name, Value: Value{Kind: Scalar, Literal: literal}},
		}}}
	}
	volatile := map[string]bool{"/exportedAt": true}

	tests := []struct {
		name            string
		base, candidate Liveset
		wantCode        RejectionCode
	}{
		{name: "listed field changed", base: object("exportedAt", "1"), candidate: object("exportedAt", "2")},
		{
			name:      "unlisted field changed",
			base:      object("other", "1"),
			candidate: object("other", "2"),
			wantCode:  UnexpectedDifference,
		},
		{
			name:      "listed field lost",
			base:      object("exportedAt", "1"),
			candidate: Liveset{Root: Value{Kind: Object}},
			wantCode:  UnexpectedDifference,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := check(tt.base, tt.candidate, nil, volatile)

			var code RejectionCode
			if got.Rejection != nil {
				code = got.Rejection.Code
			}
			if code != tt.wantCode {
				t.Fatalf("check() rejection code = %q, want %q", code, tt.wantCode)
			}
			if tt.wantCode == "" && got.Differences[0].Allowed != Volatile {
				t.Errorf("check() difference = %+v, want allowed as volatile", got.Differences[0])
			}
		})
	}
}
