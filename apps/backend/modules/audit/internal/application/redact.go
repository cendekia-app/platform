// Package application holds the audit use cases: what an entry may say before it is chained.
package application

import (
	"bytes"
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Change is one changed field as a module reports it.
type Change struct {
	Field    string
	Old, New json.RawMessage
	Secret   bool
}

// Kept is one changed field as it is chained: a field whose value may not be kept has Secret set and no values.
type Kept struct {
	Field  string          `json:"field"`
	Secret bool            `json:"secret"`
	Old    json.RawMessage `json:"old,omitempty"`
	New    json.RawMessage `json:"new,omitempty"`
}

// Policy is the central allowlist of FR-005: for each audited action, the field paths whose old and new values may
// be kept. Array indexes in a path are written as [] ("lines[].amount"). Every other field, and every personal field
// whatever the allowlist says, keeps only its name and that it changed.
type Policy struct {
	allowed map[string]map[string]bool
}

// NewPolicy builds the allowlist from each action's permitted fields.
func NewPolicy(fields map[string][]string) *Policy {
	p := &Policy{allowed: map[string]map[string]bool{}}
	for action, paths := range fields {
		set := p.allowed[action]
		if set == nil {
			set = map[string]bool{}
			p.allowed[action] = set
		}
		for _, path := range paths {
			set[normalize(path)] = true
		}
	}
	return p
}

// maxField is the longest field path an entry keeps, as the API schema allows.
const maxField = 100

// Redact applies the allowlist to the changes of one action, recursively: a structured value is split into its leaf
// fields and each leaf is judged on its own path, so an allowed parent never carries a personal child. A leaf whose
// old and new values are equal is dropped. The result is sorted by field so the same write always chains the same.
func (p *Policy) Redact(action string, changes []Change) []Kept {
	out := make([]Kept, 0, len(changes))
	seen := map[string]int{}
	add := func(k Kept) {
		if i, ok := seen[k.Field]; ok {
			out[i] = Kept{Field: k.Field, Secret: true} // the same path reported twice keeps no value
			return
		}
		seen[k.Field] = len(out)
		out = append(out, k)
	}
	for _, c := range changes {
		field := cleanPath(c.Field)
		if c.Secret {
			add(Kept{Field: field, Secret: true})
			continue
		}
		old, oldOK := decode(c.Old)
		neu, newOK := decode(c.New)
		if !oldOK || !newOK {
			add(Kept{Field: field, Secret: true}) // unreadable values are never kept
			continue
		}
		p.walk(action, field, old, neu, add)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Field < out[j].Field })
	return out
}

// absent marks a side of a change that has no value (a create or a removal).
type absent struct{}

func decode(raw json.RawMessage) (any, bool) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return absent{}, true
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return nil, false
	}
	return v, true
}

type shape int

const (
	none shape = iota
	object
	list
	leaf
	conflict
)

func shapeOf(v any) shape {
	switch v.(type) {
	case absent:
		return none
	case map[string]any:
		return object
	case []any:
		return list
	default:
		return leaf
	}
}

// pair reports the shape both sides share, treating an absent side as either, or conflict when they differ.
func pair(a, b shape) shape {
	switch {
	case a == b:
		return a
	case a == none:
		return b
	case b == none:
		return a
	default:
		return conflict
	}
}

func (p *Policy) walk(action, path string, old, neu any, add func(Kept)) {
	switch pair(shapeOf(old), shapeOf(neu)) {
	case object:
		oldMap, _ := old.(map[string]any)
		newMap, _ := neu.(map[string]any)
		keys := map[string]bool{}
		for k := range oldMap {
			keys[k] = true
		}
		for k := range newMap {
			keys[k] = true
		}
		for k := range keys {
			p.walk(action, join(path, k), side(oldMap, k), side(newMap, k), add)
		}
	case list:
		oldList, _ := old.([]any)
		newList, _ := neu.([]any)
		for i := range max(len(oldList), len(newList)) {
			p.walk(action, path+"["+strconv.Itoa(i)+"]", item(oldList, i), item(newList, i), add)
		}
	case leaf:
		p.leaf(action, path, old, neu, add)
	case none:
	case conflict:
		// A value changed shape (a list became text, say): there is no leaf to compare, so keep the name only.
		add(Kept{Field: path, Secret: true})
	}
}

func (p *Policy) leaf(action, path string, old, neu any, add func(Kept)) {
	if equal(old, neu) {
		return
	}
	if !p.allowed[action][normalize(path)] || personal(path) {
		add(Kept{Field: path, Secret: true})
		return
	}
	add(Kept{Field: path, Old: encode(old), New: encode(neu)})
}

func side(m map[string]any, k string) any {
	v, ok := m[k]
	if !ok {
		return absent{}
	}
	return v
}

func item(l []any, i int) any {
	if i >= len(l) {
		return absent{}
	}
	return l[i]
}

func equal(a, b any) bool {
	_, aAbsent := a.(absent)
	_, bAbsent := b.(absent)
	if aAbsent || bAbsent {
		return aAbsent && bAbsent
	}
	return bytes.Equal(encode(a), encode(b))
}

func encode(v any) json.RawMessage {
	if _, ok := v.(absent); ok {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return b
}

var (
	index   = regexp.MustCompile(`\[[0-9]+\]`)
	invalid = regexp.MustCompile(`[^a-zA-Z0-9_.\[\]]`)
)

// normalize writes every array index of a path as [], the form the allowlist uses.
func normalize(path string) string { return index.ReplaceAllString(path, "[]") }

// cleanPath keeps a path inside the API's field pattern and length.
func cleanPath(path string) string {
	path = invalid.ReplaceAllString(path, "_")
	if path == "" || !unicode.IsLetter(rune(path[0])) {
		path = "f" + path
	}
	if len(path) > maxField {
		path = path[:maxField]
	}
	return path
}

func join(path, key string) string { return cleanPath(path + "." + key) }

// personalWords are the words of a field name that mark it as a credential, a national personal identifier, a
// contact detail, a photo or another personal field. Such a field never keeps its values, even when allowlisted.
var personalWords = map[string]bool{
	"pin": true, "password": true, "passcode": true, "passphrase": true, "secret": true, "token": true, "otp": true,
	"credential": true, "credentials": true, "nik": true, "nisn": true, "nip": true, "nuptk": true, "kk": true,
	"nokk": true, "ktp": true, "passport": true, "npwp": true, "phone": true, "mobile": true, "whatsapp": true,
	"wa": true, "telepon": true, "hp": true, "email": true, "address": true, "alamat": true, "photo": true,
	"foto": true, "avatar": true, "picture": true, "image": true, "selfie": true, "signature": true, "name": true,
	"nama": true, "fullname": true, "birthdate": true, "birthday": true, "birthplace": true, "dob": true,
	"religion": true, "agama": true, "health": true, "medical": true, "diagnosis": true, "disability": true,
}

// personal reports whether any word of any segment of path is personal. Words split at camelCase, underscores,
// dots and indexes, so guardianPhone and contact.email both match.
func personal(path string) bool {
	for _, w := range words(path) {
		if personalWords[w] {
			return true
		}
	}
	return false
}

func words(path string) []string {
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, strings.ToLower(cur.String()))
			cur.Reset()
		}
	}
	runes := []rune(path)
	for i, r := range runes {
		switch {
		case !unicode.IsLetter(r) && !unicode.IsDigit(r):
			flush()
		case unicode.IsUpper(r) && i > 0 && (unicode.IsLower(runes[i-1]) ||
			(i+1 < len(runes) && unicode.IsLower(runes[i+1]) && unicode.IsUpper(runes[i-1]))):
			flush()
			cur.WriteRune(r)
		default:
			cur.WriteRune(r)
		}
	}
	flush()
	return out
}
