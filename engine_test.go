package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// tempHome keeps the tests away from the real settings and state.
func tempHome(t *testing.T) string {
	home := t.TempDir()
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "APPDATA", "LOCALAPPDATA"} {
		t.Setenv(name, home)
	}
	return home
}

func undoAll(t *testing.T) {
	t.Helper()
	apps, err := loadApps()
	if err != nil {
		t.Fatal(err)
	}
	if err := undo(paint{}, apps, options{}); err != nil {
		t.Fatal(err)
	}
}

func applyAll(t *testing.T, app string, settings ...setting) {
	t.Helper()
	st, err := loadState()
	if err != nil {
		t.Fatal(err)
	}
	if err := apply(st, app, settings); err != nil {
		t.Fatal(err)
	}
	for _, s := range settings {
		if off, err := s.isOff(); !off || err != nil {
			t.Fatalf("%s is not off after apply: %v", s.Key, err)
		}
	}
}

func read(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func gone(t *testing.T, file string) {
	t.Helper()
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("%s is still there", file)
	}
}

func TestUndoRestoresFiles(t *testing.T) {
	const editor = "// mine\n{\n    \"a\": 1, // one\n}\n"
	const policies = "{\"policies\": {\"DisablePocket\":true},   \"note\": \"<kept>\"}"
	for name, c := range map[string]struct {
		before string // "" means there is no file
		make   func(file string) []setting
	}{
		"editor settings": {editor, func(f string) []setting {
			return []setting{{Kind: "settings", Where: f, Key: "chat.disableAIFeatures", Value: true}}
		}},
		"editor settings, no file": {"", func(f string) []setting {
			return []setting{{Kind: "settings", Where: f, Key: "disable_ai", Value: true}}
		}},
		"editor settings, value was false": {"{\"disable_ai\": false}", func(f string) []setting {
			return []setting{{Kind: "settings", Where: f, Key: "disable_ai", Value: true}}
		}},
		"policy file": {policies, func(f string) []setting {
			return []setting{{Kind: "json", Where: f, Key: "policies.AIControls.Default.Value", Value: "blocked"},
				{Kind: "json", Where: f, Key: "policies.AIControls.Translations.Value", Value: "available"}}
		}},
		"policy file, no file": {"", func(f string) []setting {
			return []setting{{Kind: "json", Where: f, Key: "GeminiSettings", Value: 1}, {Kind: "json", Where: f, Key: "HelpMeWriteSettings", Value: 2}}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			file := filepath.Join(tempHome(t), "app", "file.json")
			if c.before != "" {
				if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte(c.before), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			applyAll(t, "vscode", c.make(file)...)
			applyAll(t, "vscode", c.make(file)...) // twice must not lose the first record
			undoAll(t)
			if c.before == "" {
				gone(t, file)
			} else {
				if got := read(t, file); got != c.before {
					t.Fatalf("want %q\ngot  %q", c.before, got)
				}
				if info, _ := os.Stat(file); runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
					t.Fatalf("mode is %v", info.Mode())
				}
			}
			dir, _ := stateDir()
			gone(t, filepath.Join(dir, "state.json"))
		})
	}
}

func TestUndoLeavesLaterChangesAlone(t *testing.T) {
	file := filepath.Join(tempHome(t), "settings.json")
	s := setting{Kind: "settings", Where: file, Key: "disable_ai", Value: true}
	applyAll(t, "zed", s)
	const later = "{\"disable_ai\": false, \"theme\": \"x\"}"
	if err := os.WriteFile(file, []byte(later), 0o644); err != nil {
		t.Fatal(err)
	}
	undoAll(t)
	if got := read(t, file); got != later {
		t.Fatalf("got %q", got)
	}
}

func TestUndoOneApp(t *testing.T) {
	home := tempHome(t)
	a := setting{Kind: "settings", Where: filepath.Join(home, "a.json"), Key: "k", Value: true}
	b := setting{Kind: "settings", Where: filepath.Join(home, "b.json"), Key: "k", Value: true}
	applyAll(t, "vscode", a)
	applyAll(t, "zed", b)
	apps, _ := loadApps()
	if err := undo(paint{}, apps, options{apps: []string{"zed"}}); err != nil {
		t.Fatal(err)
	}
	gone(t, b.Where)
	if off, _ := a.isOff(); !off {
		t.Fatal("undoing one app also undid the other")
	}
	undoAll(t)
	gone(t, a.Where)
}

func TestLinkedSettingsStayLinked(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("links need extra rights on Windows")
	}
	home := tempHome(t)
	real, link := filepath.Join(home, "dotfiles.json"), filepath.Join(home, "settings.json")
	if err := os.WriteFile(real, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	applyAll(t, "vscode", setting{Kind: "settings", Where: link, Key: "k", Value: true})
	if info, _ := os.Lstat(link); info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("the link was replaced by a file")
	}
	if !strings.Contains(read(t, real), "true") {
		t.Fatal("the linked file didn't change")
	}
}

func TestBrokenPolicyFileIsLeftAlone(t *testing.T) {
	file := filepath.Join(tempHome(t), "policies.json")
	if err := os.WriteFile(file, []byte("{oops"), 0o644); err != nil {
		t.Fatal(err)
	}
	st, _ := loadState()
	if apply(st, "firefox", []setting{{Kind: "json", Where: file, Key: "a", Value: 1}}) == nil {
		t.Fatal("no error")
	}
	if got := read(t, file); got != "{oops" {
		t.Fatalf("got %q", got)
	}
}

func TestAppFiles(t *testing.T) {
	apps, err := loadApps()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range apps {
		if a.ID == "" || a.Name == "" || len(a.Switches) == 0 {
			t.Errorf("%q is incomplete", a.ID)
		}
		for goos, spec := range a.Store {
			if len(a.Installed[goos]) == 0 {
				t.Errorf("%s: no way to tell if it is installed on %s", a.ID, goos)
			}
			wants := map[string]string{"profile": spec.Domain, "registry": spec.Key, "json": spec.File, "settings": spec.File}[spec.Type]
			if wants == "" {
				t.Errorf("%s: the %s store is incomplete", a.ID, goos)
			}
		}
		seen := map[string]bool{}
		for _, s := range a.Switches {
			if s.Name == "" || !strings.HasPrefix(s.Source, "https://") {
				t.Errorf("%s: %s needs a name and a link to the vendor's documentation", a.ID, s.Key)
			}
			if seen[s.At+s.Key] {
				t.Errorf("%s: %s is there twice", a.ID, s.Key)
			}
			seen[s.At+s.Key] = true
			switch s.Value.(type) {
			case bool, float64, string:
			default:
				t.Errorf("%s: %s has a value of type %T", a.ID, s.Key, s.Value)
			}
		}
	}
	if _, err := loadManual(); err != nil {
		t.Error(err)
	}
}

func TestProfile(t *testing.T) {
	data := buildProfile(map[string]map[string]any{
		"com.example": {"Number": 2.0, "Off": false, "Text": "a < b & c", "Deep": map[string]any{"Value": "blocked"}},
	}, map[string]string{"com.example": "Example"})
	if runtime.GOOS != "darwin" {
		t.Skip("plutil is only on macOS")
	}
	file := filepath.Join(t.TempDir(), "p.mobileconfig")
	if err := os.WriteFile(file, data, 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("/usr/bin/plutil", "-convert", "json", "-o", "-", file).CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	var doc struct{ PayloadContent []map[string]any }
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	p := doc.PayloadContent[0]
	if p["Number"] != 2.0 || p["Off"] != false || p["Text"] != "a < b & c" || p["Deep"].(map[string]any)["Value"] != "blocked" || p["PayloadType"] != "com.example" {
		t.Fatalf("got %v", p)
	}
}
