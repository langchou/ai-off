package main

import (
	"strings"
	"testing"
)

func TestSettingsRoundTrip(t *testing.T) {
	const key = "chat.disableAIFeatures"
	for name, s := range map[string]string{
		"empty object":      "{}",
		"plain":             "{\n    \"a\": 1,\n    \"b\": [1, 2]\n}\n",
		"two spaces":        "{\n  \"a\": 1\n}",
		"tabs":              "{\n\t\"a\": {\"x\": \"}\"}\n}\n",
		"one line":          "{\"a\":1}",
		"comments":          "// top\n/* { */\n{ // first\n    // \"chat.disableAIFeatures\": false,\n    \"a\": 1, // one\n    \"b\": \"// no comment\", /* } */\n}\n// end\n",
		"trailing comma":    "{\n    \"a\": 1,\n}\n",
		"windows lines":     "{\r\n    \"a\": 1\r\n}\r\n",
		"byte order mark":   "\ufeff{\n    \"a\": 1\n}\n",
		"only a comment":    "{\n    // nothing here yet\n}\n",
		"escaped quote":     "{\n    \"a\\\"b\": \"c\\\\\"\n}\n",
		"nested same key":   "{\n    \"[go]\": {\"chat.disableAIFeatures\": false}\n}\n",
		"numbers and nulls": "{\"a\":-1.5e3,\"b\":null,\"c\":true}",
	} {
		t.Run(name, func(t *testing.T) {
			if _, ok, err := getSetting(s, key); ok || err != nil {
				t.Fatalf("before: found %v, error %v", ok, err)
			}
			set, err := setSetting(s, key, true)
			if err != nil {
				t.Fatal(err)
			}
			if v, ok, err := getSetting(set, key); v != true || !ok || err != nil {
				t.Fatalf("after: got %v %v %v in\n%s", v, ok, err, set)
			}
			back, err := removeSetting(set, key)
			if err != nil {
				t.Fatal(err)
			}
			if back != s {
				t.Fatalf("the file changed\nwant %q\ngot  %q", s, back)
			}
		})
	}
}

func TestSetReplacesAnExistingValue(t *testing.T) {
	in := "{\n    \"k\": false, // mine\n    \"b\": 2\n}\n"
	out, err := setSetting(in, "k", true)
	if want := "{\n    \"k\": true, // mine\n    \"b\": 2\n}\n"; out != want || err != nil {
		t.Fatalf("got %q, %v", out, err)
	}
}

func TestRemoveAfterTheUserEditedTheFile(t *testing.T) {
	for in, want := range map[string]string{
		"{\"a\": 1, \"k\": true}":                                 "{\"a\": 1 }",
		"{\"a\": 1, \"k\": true, \"b\": 2}":                       "{\"a\": 1, \"b\": 2}",
		"{\n  \"a\": 1,\n  \"k\": true // note\n}\n":              "{\n  \"a\": 1\n   // note\n}\n",
		"{\n  \"a\": 1, // one\n  \"k\": true, // k\n \"b\":2}\n": "{\n  \"a\": 1, // one\n  // k\n \"b\":2}\n",
		"{ \"k\": true }":                                         "{  }",
	} {
		got, err := removeSetting(in, "k")
		if err != nil || got != want {
			t.Errorf("%q\nwant %q\ngot  %q %v", in, want, got, err)
		}
	}
}

func TestBrokenFilesAreRefused(t *testing.T) {
	for _, s := range []string{"[1]", "{", "{\"a\" 1}", "{\"a\": 1 \"b\": 2}", "{\"a\": }", "{\"a\": [1}", "{} {}", "{\"a\": \"x}", "nope", "{\"a\": tru}"} {
		if out, err := setSetting(s, "k", true); err == nil {
			t.Errorf("%q was changed to %q", s, out)
		}
	}
}

func FuzzSettings(f *testing.F) {
	for _, s := range []string{"{}", "{\"a\":1,}", "// c\n{ /*x*/ \"a\": [\"]\"], }", "{\"k\":false,\"k\":1}", "{\"a\":1/*,*/,\"k\":2//\n}"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		_, had, err := getSetting(s, "k")
		if err != nil {
			return
		}
		set, err := setSetting(s, "k", true)
		if err != nil {
			t.Fatalf("can read but not set %q: %v", s, err)
		}
		if v, ok, err := getSetting(set, "k"); v != true || !ok || err != nil {
			t.Fatalf("%q became %q: %v %v %v", s, set, v, ok, err)
		}
		if had || isBlank(s) {
			return
		}
		back, err := removeSetting(set, "k")
		if members, _, _ := scanObject(s); len(members) == 0 {
			// "{}" and "{\n}" look the same once a key is in them.
			back, s = strings.Join(strings.Fields(back), ""), strings.Join(strings.Fields(s), "")
		}
		if err != nil || back != s {
			t.Fatalf("%q came back as %q: %v", s, back, err)
		}
	})
}
