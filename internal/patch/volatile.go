package patch

// volatilePaths lists JSON Pointers of service fields that Tone Studio may
// change by itself on export. It is empty because two exports of one Liveset
// are byte-identical. A new entry needs an explanation in research.md of
// feature 001 and an update of the pinned test.
var volatilePaths = map[string]bool{}
