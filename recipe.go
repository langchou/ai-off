package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"sort"
	"strings"
)

//go:embed apps/*.json
var appFiles embed.FS

// Switch is one documented vendor setting that turns an AI feature off.
type Switch struct {
	Key     string `json:"key"`
	Value   any    `json:"value"`
	Name    string `json:"name"`
	Source  string `json:"source"`            // vendor documentation
	At      string `json:"at,omitempty"`      // registry key, if it differs from the app's
	Keep    bool   `json:"keep,omitempty"`    // keeps something on, so it isn't listed as an AI feature
	OptIn   string `json:"optin,omitempty"`   // only applied with this flag
	Warning string `json:"warning,omitempty"` // what undo can't bring back
}

// StoreSpec says where an app reads its settings on one operating system.
type StoreSpec struct {
	Type   string         `json:"type"` // profile, registry, json or settings
	Domain string         `json:"domain,omitempty"`
	Key    string         `json:"key,omitempty"`
	File   string         `json:"file,omitempty"`
	Also   string         `json:"also,omitempty"`   // other files the app reads, for the status only
	Under  string         `json:"under,omitempty"`  // object in the file that holds the settings
	Seed   []string       `json:"seed,omitempty"`   // files the app stops reading once File exists
	Always map[string]any `json:"always,omitempty"` // extra values the app needs
}

type App struct {
	ID        string               `json:"id"`
	Name      string               `json:"name"`
	Installed map[string][]string  `json:"installed"`
	Store     map[string]StoreSpec `json:"store"`
	After     string               `json:"after,omitempty"`
	Switches  []Switch             `json:"switches"`
}

// Manual is a setting that only the app itself can change.
type Manual struct {
	Name   string   `json:"name"`
	OS     []string `json:"os"`
	Steps  string   `json:"steps"`
	Source string   `json:"source"`
}

func loadApps() ([]App, error) {
	entries, err := appFiles.ReadDir("apps")
	if err != nil {
		return nil, err
	}
	var apps []App
	for _, e := range entries {
		if e.Name() == "manual.json" {
			continue
		}
		data, err := appFiles.ReadFile(path.Join("apps", e.Name()))
		if err != nil {
			return nil, err
		}
		var a App
		if err := json.Unmarshal(data, &a); err != nil {
			return nil, fmt.Errorf("apps/%s: %w", e.Name(), err)
		}
		apps = append(apps, a)
	}
	order := map[string]int{"windows": 0, "chrome": 1, "edge": 2, "firefox": 3, "brave": 4}
	rank := func(id string) int {
		if n, ok := order[id]; ok {
			return n
		}
		return len(order)
	}
	sort.SliceStable(apps, func(i, j int) bool { return rank(apps[i].ID) < rank(apps[j].ID) })
	return apps, nil
}

func loadManual() ([]Manual, error) {
	data, err := appFiles.ReadFile("apps/manual.json")
	if err != nil {
		return nil, err
	}
	var m []Manual
	return m, json.Unmarshal(data, &m)
}

// expand replaces $NAME with the environment variable. Unlike os.ExpandEnv it
// knows names with parentheses, such as $ProgramFiles(x86).
func expand(p string) string {
	for _, name := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA", "APPDATA", "SystemRoot", "HOME"} {
		if !strings.Contains(p, "$"+name) {
			continue
		}
		v := os.Getenv(name)
		if name == "HOME" && v == "" {
			v, _ = os.UserHomeDir()
		}
		p = strings.ReplaceAll(p, "$"+name, v)
	}
	return p
}

func (a App) installedOn(goos string) bool {
	for _, p := range a.Installed[goos] {
		if _, err := os.Stat(expand(p)); err == nil {
			return true
		}
	}
	return false
}
