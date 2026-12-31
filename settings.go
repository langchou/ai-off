package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Editors keep their settings in JSON with comments. These functions change
// one key and leave every other byte of the file alone.

type member struct {
	key                string
	keyStart           int
	valStart, valueEnd int
}

var errNotObject = errors.New("the file is not a JSON object")

// scanObject finds the members of the object at the top of s. open is the
// position of its opening brace.
func scanObject(s string) (members []member, open int, err error) {
	i := skipSpace(s, len(s)-len(strings.TrimPrefix(s, "\ufeff")))
	if i >= len(s) || s[i] != '{' {
		return nil, 0, errNotObject
	}
	open = i
	i = skipSpace(s, i+1)
	for i < len(s) && s[i] != '}' {
		m := member{keyStart: i}
		end, err := skipString(s, i)
		if err != nil {
			return nil, 0, err
		}
		if err := json.Unmarshal([]byte(s[i:end]), &m.key); err != nil {
			return nil, 0, err
		}
		i = skipSpace(s, end)
		if i >= len(s) || s[i] != ':' {
			return nil, 0, fmt.Errorf("expected a colon after %q", m.key)
		}
		m.valStart = skipSpace(s, i+1)
		if m.valueEnd, err = skipValue(s, m.valStart); err != nil {
			return nil, 0, err
		}
		members = append(members, m)
		i = skipSpace(s, m.valueEnd)
		if i < len(s) && s[i] == ',' {
			i = skipSpace(s, i+1)
		} else if i < len(s) && s[i] != '}' {
			return nil, 0, fmt.Errorf("expected a comma after %q", m.key)
		}
	}
	if i >= len(s) {
		return nil, 0, errors.New("the file ends too early")
	}
	if rest := skipSpace(s, i+1); rest != len(s) {
		return nil, 0, errors.New("unexpected text after the last brace")
	}
	return members, open, nil
}

// skipSpace moves past white space and comments.
func skipSpace(s string, i int) int {
	for i < len(s) {
		switch {
		case s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r':
			i++
		case strings.HasPrefix(s[i:], "//"):
			n := strings.IndexByte(s[i:], '\n')
			if n < 0 {
				return len(s)
			}
			i += n + 1
		case strings.HasPrefix(s[i:], "/*"):
			n := strings.Index(s[i+2:], "*/")
			if n < 0 {
				return len(s)
			}
			i += n + 4
		default:
			return i
		}
	}
	return i
}

func skipString(s string, i int) (int, error) {
	if i >= len(s) || s[i] != '"' {
		return 0, errors.New("expected a string")
	}
	for i++; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '"':
			return i + 1, nil
		case '\n':
			return 0, errors.New("a string is not closed")
		}
	}
	return 0, errors.New("a string is not closed")
}

func skipValue(s string, i int) (int, error) {
	if i >= len(s) {
		return 0, errors.New("a value is missing")
	}
	switch s[i] {
	case '"':
		return skipString(s, i)
	case '{', '[':
		var stack []byte
		for i < len(s) {
			i = skipSpace(s, i)
			if i >= len(s) {
				break
			}
			switch c := s[i]; c {
			case '"':
				end, err := skipString(s, i)
				if err != nil {
					return 0, err
				}
				i = end
				continue
			case '{':
				stack = append(stack, '}')
			case '[':
				stack = append(stack, ']')
			case '}', ']':
				if stack[len(stack)-1] != c {
					return 0, errors.New("brackets don't match")
				}
				stack = stack[:len(stack)-1]
				if len(stack) == 0 {
					return i + 1, nil
				}
			}
			i++
		}
		return 0, errors.New("a bracket is not closed")
	}
	start := i
	for i < len(s) && !strings.ContainsRune(",}] \t\r\n/", rune(s[i])) {
		i++
	}
	if !json.Valid([]byte(s[start:i])) {
		return 0, fmt.Errorf("can't read the value %q", s[start:i])
	}
	return i, nil
}

func isBlank(s string) bool { return strings.TrimSpace(strings.TrimPrefix(s, "\ufeff")) == "" }

// lastMember returns the last member with this key, which is the one that
// counts if a key is there twice.
func lastMember(members []member, key string) (member, bool) {
	for i := len(members) - 1; i >= 0; i-- {
		if members[i].key == key {
			return members[i], true
		}
	}
	return member{}, false
}

func getSetting(s, key string) (value any, ok bool, err error) {
	if isBlank(s) {
		return nil, false, nil
	}
	members, _, err := scanObject(s)
	if err != nil {
		return nil, false, err
	}
	m, ok := lastMember(members, key)
	if !ok {
		return nil, false, nil
	}
	raw := s[m.valStart:m.valueEnd]
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		return raw, true, nil // an object with comments, which is never a value we set
	}
	return value, true, nil
}

func newline(s string) string {
	if strings.Contains(s, "\r\n") {
		return "\r\n"
	}
	return "\n"
}

// insertion is the text that setSetting adds after the opening brace.
func insertion(s string, members []member, open int, key string, raw []byte) string {
	indent := "    "
	if len(members) > 0 {
		line := s[strings.LastIndexByte(s[:members[0].keyStart], '\n')+1 : members[0].keyStart]
		if line != "" && strings.Trim(line, " \t") == "" {
			indent = line
		}
	}
	k, _ := json.Marshal(key)
	text := newline(s) + indent + string(k) + ": " + string(raw)
	if len(members) > 0 {
		return text + ","
	}
	if next := open + 1; next < len(s) && s[next] == '}' {
		return text + newline(s)
	}
	return text
}

func setSetting(s, key string, value any) (string, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	if isBlank(s) {
		s = "{}\n"
	}
	members, open, err := scanObject(s)
	if err != nil {
		return "", err
	}
	if m, ok := lastMember(members, key); ok {
		return s[:m.valStart] + string(raw) + s[m.valueEnd:], nil
	}
	return s[:open+1] + insertion(s, members, open, key, raw) + s[open+1:], nil
}

func removeSetting(s, key string) (string, error) {
	members, open, err := scanObject(s)
	if err != nil {
		return "", err
	}
	m, ok := lastMember(members, key)
	if !ok {
		return s, nil
	}
	// The common case: the text is still exactly as setSetting left it.
	for _, tail := range []string{",", newline(s), ""} {
		start := open + 1
		end := m.valueEnd + len(tail)
		if members[0] != m || end > len(s) || s[m.valueEnd:end] != tail {
			continue
		}
		rest := s[:start] + s[end:]
		if again, err := setSetting(rest, key, json.RawMessage(s[m.valStart:m.valueEnd])); err == nil && again == s {
			return rest, nil
		}
	}
	// Otherwise take out the member and one comma, and keep all comments.
	if next := skipSpace(s, m.valueEnd); s[next] == ',' {
		return s[:m.keyStart] + s[m.valueEnd:next] + strings.TrimLeft(s[next+1:], " \t"), nil
	}
	for i, prev := range members {
		if prev == m && i > 0 {
			before := members[i-1].valueEnd
			comma := skipSpace(s, before)
			return s[:before] + s[before:comma] + s[comma+1:m.keyStart] + s[m.valueEnd:], nil
		}
	}
	return s[:m.keyStart] + s[m.valueEnd:], nil
}
