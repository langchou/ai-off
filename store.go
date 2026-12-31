package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
)

// setting is one switch at the place where the app reads it on this computer.
type setting struct {
	Kind  string // registry, json, settings or profile
	Where string // registry key, file or preference domain
	Key   string // dots separate nested names, except in "settings"
	Value any
	spec  StoreSpec
}

func (s Switch) setting(spec StoreSpec) setting {
	out := setting{Kind: spec.Type, Key: s.Key, Value: s.Value, spec: spec}
	switch spec.Type {
	case "registry":
		out.Where = spec.Key
		if s.At != "" {
			out.Where = s.At
		}
		if i := strings.LastIndexByte(s.Key, '.'); i >= 0 {
			out.Where += `\` + strings.ReplaceAll(s.Key[:i], ".", `\`)
			out.Key = s.Key[i+1:]
		}
	case "json":
		out.Where = expand(spec.File)
		if spec.Under != "" {
			out.Key = spec.Under + "." + s.Key
		}
	case "settings":
		out.Where = expand(spec.File)
	case "profile":
		out.Where = spec.Domain
	}
	return out
}

func (s setting) read() (any, bool, error) {
	switch s.Kind {
	case "registry":
		return readRegistry(s.Where, s.Key)
	case "settings":
		data, err := os.ReadFile(s.Where)
		if errors.Is(err, fs.ErrNotExist) {
			return nil, false, nil
		} else if err != nil {
			return nil, false, err
		}
		return getSetting(string(data), s.Key)
	case "json":
		files := []string{s.Where}
		if s.spec.Also != "" {
			more, _ := filepath.Glob(expand(s.spec.Also))
			files = append(files, more...)
		}
		for _, f := range files {
			doc, _, err := readJSON(f)
			if err != nil {
				return nil, false, err
			}
			if v, ok := lookup(doc, s.Key); ok {
				return v, true, nil
			}
		}
		return nil, false, nil
	case "profile":
		doc, err := readManagedPreferences(s.Where)
		if err != nil {
			return nil, false, err
		}
		v, ok := lookup(doc, s.Key)
		return v, ok, nil
	}
	return nil, false, fmt.Errorf("unknown kind of setting %q", s.Kind)
}

func (s setting) isOff() (bool, error) {
	v, ok, err := s.read()
	return ok && sameValue(v, s.Value), err
}

// sameValue compares values from JSON, the registry and property lists, which
// don't agree on whether false is a number.
func sameValue(a, b any) bool { return reflect.DeepEqual(plain(a), plain(b)) }

func plain(v any) any {
	switch v := v.(type) {
	case bool:
		if v {
			return 1.0
		}
		return 0.0
	case int:
		return float64(v)
	case uint64:
		return float64(v)
	}
	return v
}

// ---- Nested values

func lookup(doc map[string]any, key string) (any, bool) {
	name, rest, nested := strings.Cut(key, ".")
	v, ok := doc[name]
	if !ok || !nested {
		return v, ok
	}
	child, ok := v.(map[string]any)
	if !ok {
		return nil, false
	}
	return lookup(child, rest)
}

func assign(doc map[string]any, key string, v any) error {
	name, rest, nested := strings.Cut(key, ".")
	if !nested {
		doc[name] = v
		return nil
	}
	child, ok := doc[name].(map[string]any)
	if !ok {
		if _, taken := doc[name]; taken {
			return fmt.Errorf("%s is not an object", name)
		}
		child = map[string]any{}
		doc[name] = child
	}
	return assign(child, rest, v)
}

// remove deletes a key, and the objects that are empty without it.
func remove(doc map[string]any, key string) {
	name, rest, nested := strings.Cut(key, ".")
	if !nested {
		delete(doc, name)
		return
	}
	if child, ok := doc[name].(map[string]any); ok {
		remove(child, rest)
		if len(child) == 0 {
			delete(doc, name)
		}
	}
}

// ---- Files

func readJSON(file string) (doc map[string]any, exists bool, err error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]any{}, false, nil
	} else if err != nil {
		return nil, false, err
	}
	doc = map[string]any{}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, true, fmt.Errorf("%s: %w", file, err)
	}
	return doc, true, nil
}

func encodeJSON(v any) []byte {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	_ = e.Encode(v)
	return b.Bytes()
}

// writeFile replaces a file in one step, so a crash can't leave half of it.
// It follows links, because dotfiles are often linked. System folders need
// sudo on Linux.
func writeFile(file string, data []byte) error {
	if real, err := filepath.EvalSymlinks(file); err == nil {
		file = real
	}
	mode := fs.FileMode(0o644)
	if info, err := os.Stat(file); err == nil {
		mode = info.Mode().Perm()
	}
	err := func() error {
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		tmp, err := os.CreateTemp(filepath.Dir(file), ".ai-off-*")
		if err != nil {
			return err
		}
		defer os.Remove(tmp.Name())
		if _, err := tmp.Write(data); err != nil {
			tmp.Close()
			return err
		}
		if err := tmp.Close(); err != nil {
			return err
		}
		if err := os.Chmod(tmp.Name(), mode); err != nil {
			return err
		}
		return os.Rename(tmp.Name(), file)
	}()
	if errors.Is(err, fs.ErrPermission) && runtime.GOOS == "linux" {
		tmp, terr := os.CreateTemp("", "ai-off-*")
		if terr != nil {
			return terr
		}
		defer os.Remove(tmp.Name())
		if _, terr := tmp.Write(data); terr != nil {
			return terr
		}
		tmp.Close()
		return sudo("install", "-D", "-m", fmt.Sprintf("%04o", mode), tmp.Name(), file)
	}
	return err
}

func removeFile(file string) error {
	err := os.Remove(file)
	if errors.Is(err, fs.ErrPermission) && runtime.GOOS == "linux" {
		return sudo("rm", "-f", file)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func sudo(args ...string) error {
	cmd := exec.Command("sudo", args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("sudo %s: %w", args[0], err)
	}
	return nil
}

func sameJSON(a, b []byte) bool {
	var x, y any
	return json.Unmarshal(a, &x) == nil && json.Unmarshal(b, &y) == nil && reflect.DeepEqual(x, y)
}
