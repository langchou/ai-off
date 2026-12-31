package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
)

// apply writes every setting of one app that isn't on this computer yet, and
// saves the state before each write.
func apply(st *state, appID string, settings []setting) error {
	for _, s := range settings {
		off, err := s.isOff()
		if err != nil {
			return err
		}
		if off {
			continue
		}
		if err := st.set(appID, s); err != nil {
			return err
		}
	}
	return nil
}

func (st *state) set(appID string, s setting) error {
	prev, had, err := s.readOwn()
	if err != nil {
		return err
	}
	st.remember(change{App: appID, Kind: s.Kind, Where: s.Where, Key: s.Key, Set: s.Value, Had: had, Prev: prev})
	switch s.Kind {
	case "registry":
		for _, key := range missingRegistryKeys(s.Where) {
			st.created(key)
		}
		if err := st.save(); err != nil {
			return err
		}
		return writeRegistry(s.Where, s.Key, s.Value)
	case "settings":
		data, err := os.ReadFile(s.Where)
		if errors.Is(err, os.ErrNotExist) {
			st.created(s.Where)
		} else if err != nil {
			return err
		}
		out, err := setSetting(string(data), s.Key, s.Value)
		if err != nil {
			return fmt.Errorf("%s: %w", s.Where, err)
		}
		if err := st.save(); err != nil {
			return err
		}
		return writeFile(s.Where, []byte(out))
	case "json":
		doc, exists, err := readJSON(s.Where)
		if err != nil {
			return err
		}
		if !exists {
			st.created(s.Where)
			for _, seed := range s.spec.Seed {
				if d, ok, err := readJSON(expand(seed)); err == nil && ok {
					doc = d
					break
				}
			}
		} else if _, known := st.Originals[s.Where]; !known && !slices.Contains(st.Created, s.Where) {
			data, err := os.ReadFile(s.Where)
			if err != nil {
				return err
			}
			st.Originals[s.Where] = string(data)
		}
		if err := assign(doc, s.Key, s.Value); err != nil {
			return fmt.Errorf("%s: %w", s.Where, err)
		}
		if err := st.save(); err != nil {
			return err
		}
		return writeFile(s.Where, encodeJSON(doc))
	}
	return fmt.Errorf("can't write settings of kind %q", s.Kind)
}

// readOwn is like read, but only looks at the place that ai-off writes to.
func (s setting) readOwn() (any, bool, error) {
	s.spec.Also = ""
	return s.read()
}

func (st *state) created(file string) {
	if !slices.Contains(st.Created, file) {
		st.Created = append(st.Created, file)
	}
}

// revert puts one setting back. It reports false if someone else has changed
// the setting since, and then leaves it alone.
func (st *state) revert(c change) (bool, error) {
	s := setting{Kind: c.Kind, Where: c.Where, Key: c.Key, Value: c.Set}
	if off, err := s.isOff(); err != nil || !off {
		return false, err
	}
	switch c.Kind {
	case "registry":
		if c.Had {
			return true, writeRegistry(c.Where, c.Key, c.Prev)
		}
		if err := deleteRegistry(c.Where, c.Key); err != nil {
			return false, err
		}
		// Take away the keys that ai-off made, from the inside out.
		for key := c.Where; strings.Contains(key, `\`); key = key[:strings.LastIndexByte(key, '\\')] {
			if slices.Contains(st.Created, key) {
				if err := deleteEmptyRegistryKey(key); err != nil {
					return true, err
				}
			}
		}
		return true, nil
	case "settings":
		data, err := os.ReadFile(c.Where)
		if err != nil {
			return false, err
		}
		var out string
		if c.Had {
			out, err = setSetting(string(data), c.Key, c.Prev)
		} else {
			out, err = removeSetting(string(data), c.Key)
		}
		if err != nil {
			return false, fmt.Errorf("%s: %w", c.Where, err)
		}
		if members, _, err := scanObject(out); err == nil && len(members) == 0 && slices.Contains(st.Created, c.Where) {
			return true, removeFile(c.Where)
		}
		return true, writeFile(c.Where, []byte(out))
	case "json":
		doc, _, err := readJSON(c.Where)
		if err != nil {
			return false, err
		}
		if c.Had {
			err = assign(doc, c.Key, c.Prev)
		} else {
			remove(doc, c.Key)
		}
		if err != nil {
			return false, err
		}
		if len(doc) == 0 && slices.Contains(st.Created, c.Where) {
			return true, removeFile(c.Where)
		}
		out := encodeJSON(doc)
		if original, ok := st.Originals[c.Where]; ok && sameJSON([]byte(original), out) {
			out = []byte(original)
		}
		return true, writeFile(c.Where, out)
	}
	return false, fmt.Errorf("can't undo settings of kind %q", c.Kind)
}
