package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// change records what was there before, so undo can put it back.
type change struct {
	App   string `json:"app"`
	Kind  string `json:"kind"`
	Where string `json:"where"`
	Key   string `json:"key"`
	Set   any    `json:"set"`
	Had   bool   `json:"had"`
	Prev  any    `json:"prev,omitempty"`
}

type state struct {
	Changes []change `json:"changes"`
	// Files that weren't there before, and the exact text of JSON files that were.
	Created   []string          `json:"created,omitempty"`
	Originals map[string]string `json:"originals,omitempty"`
	// What the Mac profile sets, per app and preference domain.
	Profile map[string]map[string]map[string]any `json:"profile,omitempty"`
}

func stateDir() (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "ai-off"), err
}

func loadState() (*state, error) {
	s := &state{Originals: map[string]string{}, Profile: map[string]map[string]map[string]any{}}
	dir, err := stateDir()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, "state.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	} else if err != nil {
		return nil, err
	}
	return s, json.Unmarshal(data, s)
}

func (s *state) save() error {
	dir, err := stateDir()
	if err != nil {
		return err
	}
	file := filepath.Join(dir, "state.json")
	if len(s.Changes) == 0 && len(s.Profile) == 0 {
		return removeFile(file)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := writeFile(file, encodeJSON(s)); err != nil {
		return err
	}
	return os.Chmod(file, 0o600)
}

// remember keeps the oldest record of a setting. Applying twice must not make
// ai-off's own value look like the user's.
func (s *state) remember(c change) {
	for i, old := range s.Changes {
		if old.Kind == c.Kind && old.Where == c.Where && old.Key == c.Key {
			s.Changes[i].Set = c.Set
			return
		}
	}
	s.Changes = append(s.Changes, c)
}
