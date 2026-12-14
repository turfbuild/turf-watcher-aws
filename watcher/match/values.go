package match

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

const (
	// maxSplit is the longest string that is taken apart. The longest ARN is
	// 2,048 bytes. A longer string still counts whole.
	maxSplit = 2048
	// maxSeparators bounds the pieces of one string. The last ones are kept,
	// since a resource's name is at the end.
	maxSeparators = 64
)

// Values are the strings an event names, against which identities are matched.
// They come from request and response bodies, so they are content: Values
// prints only its size, and a holder drops it once the event is matched.
type Values struct {
	set map[string]struct{}
}

// NewValues collects every scalar, at any depth, of an event's request
// parameters and response elements, and its resources' ARNs. Either body may
// be empty or null.
//
// Some strings yield more than themselves, because one event spells a name in
// a way another does not:
//
//   - an ARN, and a partial ARN that starts at the account id, yield the
//     resource part, what follows each ":" or "/" in it, and each piece between
//   - "name:qualifier" yields both halves
//   - "/hostedzone/Z1" yields "Z1"
//   - a domain name yields its lower-case form without a trailing dot
func NewValues(requestParameters, responseElements json.RawMessage, arns []string) (Values, error) {
	v := Values{set: make(map[string]struct{}, 64)}
	for _, body := range []json.RawMessage{requestParameters, responseElements} {
		if len(body) == 0 {
			continue
		}
		dec := json.NewDecoder(bytes.NewReader(body))
		dec.UseNumber()
		var leaf any
		if err := dec.Decode(&leaf); err != nil {
			// The decoder's error can quote the body, so it is not passed on.
			return Values{}, fmt.Errorf("an event body of %d bytes is not JSON", len(body))
		}
		eachScalar(leaf, v.addLeaf)
	}
	for _, arn := range arns {
		v.addLeaf(arn)
	}
	return v, nil
}

// Len is the number of distinct values.
func (v Values) Len() int { return len(v.set) }

// String names no value.
func (v Values) String() string { return fmt.Sprintf("%d values", len(v.set)) }

// GoString names no value.
func (v Values) GoString() string { return v.String() }

func (v Values) has(s string) bool {
	_, ok := v.set[s]
	return ok
}

// eachScalar calls f with the text of every scalar under x. Nulls and empty
// strings have none.
func eachScalar(x any, f func(string)) {
	switch x := x.(type) {
	case map[string]any:
		for _, e := range x {
			eachScalar(e, f)
		}
	case []any:
		for _, e := range x {
			eachScalar(e, f)
		}
	case string:
		if x != "" {
			f(x)
		}
	case json.Number:
		f(numberText(x))
	case bool:
		f(strconv.FormatBool(x))
	}
}

// numberText spells equal numbers alike: 80, 80.0 and 8e1.
func numberText(n json.Number) string {
	s := n.String()
	if !strings.ContainsAny(s, ".eE") {
		return s
	}
	f, err := n.Float64()
	if err != nil {
		return s
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func (v Values) addLeaf(s string) {
	if s == "" {
		return
	}
	v.add(s)
	if len(s) > maxSplit {
		return
	}
	if a, ok := parseARN(s); ok {
		v.addResource(a.resource)
		return
	}
	if len(s) > 13 && s[12] == ':' && isAccountID(s[:12]) {
		v.addResource(s[13:])
		return
	}
	if s[0] == '/' {
		// Only the form "/type/id". A longer path, such as a log group's or a
		// parameter's, is a name of its own, and its last part is usually the
		// name of something else.
		if _, id, ok := strings.Cut(s[1:], "/"); ok && !strings.Contains(id, "/") {
			v.add(id)
		}
		return
	}
	if name, qualifier, ok := strings.Cut(s, ":"); ok && isName(name) && isName(qualifier) {
		v.add(name)
		v.add(qualifier)
	}
}

// addResource adds the resource part of an ARN and its pieces.
// "log-group:/aws/lambda/f:*" yields "/aws/lambda/f" among others, and
// "parameter/a/b" yields "/a/b", "a/b" and "b".
func (v Values) addResource(r string) {
	v.add(r)
	v.addHeads(r)
	n := 0
	for i := len(r) - 1; i >= 0 && n < maxSeparators; i-- {
		if r[i] != ':' && r[i] != '/' {
			continue
		}
		n++
		if r[i] == '/' {
			v.add(r[i:])
			v.addHeads(r[i:])
		}
		v.add(r[i+1:])
		v.addHeads(r[i+1:])
	}
}

// addHeads adds s up to its first ":", which drops a qualifier, and up to its
// first separator, which is one piece.
func (v Values) addHeads(s string) {
	if i := strings.IndexByte(s, ':'); i > 0 {
		v.add(s[:i])
	}
	if i := strings.IndexAny(s, ":/"); i > 0 {
		v.add(s[:i])
	}
}

func (v Values) add(s string) {
	if s == "" {
		return
	}
	v.set[s] = struct{}{}
	if d, ok := domainName(s); ok {
		v.set[d] = struct{}{}
	}
}

// domainName answers the form in which domain names compare: lower-case, no
// trailing dot, and "*" for Route 53's "\052". ok is false for a string that
// is not shaped like a domain name, which compares exactly.
func domainName(s string) (string, bool) {
	if len(s) > 255 || strings.IndexByte(s, '.') <= 0 {
		return "", false
	}
	if strings.HasPrefix(s, `\052.`) {
		s = "*" + s[len(`\052`):]
	}
	s = strings.TrimSuffix(s, ".")
	last := strings.LastIndexByte(s, '.')
	if last <= 0 || last == len(s)-1 {
		return "", false
	}
	for i := range len(s) {
		c := s[i]
		if !isAlnum(c) && c != '.' && c != '-' && c != '_' && (c != '*' || i != 0) {
			return "", false
		}
	}
	// A version or an IPv4 address ends in a digit group.
	if c := s[last+1]; c >= '0' && c <= '9' {
		return "", false
	}
	return strings.ToLower(s), true
}

// isName reports whether s could be a resource's name or a qualifier, as in
// "name:3" or "name:$LATEST".
func isName(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if c := s[i]; !isAlnum(c) && c != '-' && c != '_' && c != '.' && c != '$' {
			return false
		}
	}
	return true
}

func isAlnum(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

func isAccountID(s string) bool {
	if len(s) != 12 {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
