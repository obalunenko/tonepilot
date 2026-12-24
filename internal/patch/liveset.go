// Package patch decides whether a changed copy of a GX-1 Liveset is acceptable.
//
// The package compares complete documents and knows nothing about the tool that
// produced the copy, so a mistake of that tool cannot hide itself.
package patch

// Kind is the kind of a JSON value.
type Kind int

// Kinds of JSON values.
const (
	Scalar Kind = iota
	Object
	Array
)

// Value is a JSON value that keeps everything a rewrite could lose: unknown
// members, member order and the exact text of scalars.
type Value struct {
	Kind     Kind
	Literal  string   // JSON text of a scalar
	Members  []Member // members of an object in file order, names are unique
	Elements []Value  // elements of an array
}

// Member is a named value of an object.
type Member struct {
	Name  string
	Value Value
}

// Member returns the value of the named object member.
func (v Value) Member(name string) (Value, bool) {
	for _, m := range v.Members {
		if m.Name == name {
			return m.Value, true
		}
	}
	return Value{}, false
}

// Liveset is a Liveset file read without interpretation of its patches.
type Liveset struct {
	SHA256 string // checksum of the file in lower-case hex
	Root   Value
}

// patches returns the patch list. Other lists of the file are not patches.
func (l Liveset) patches() []Value {
	data, ok := l.Root.Member("data")
	if !ok || len(data.Elements) == 0 {
		return nil
	}
	return data.Elements[0].Elements
}
