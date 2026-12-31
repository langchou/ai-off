// Writes the tables in the READMEs from the files in apps/.
//
//	go run ./tools/readme          update
//	go run ./tools/readme -check   fail if they are out of date
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type app struct {
	ID, Name string
	Store    map[string]any
	Switches []struct {
		Name, Source, OptIn string
		Keep                bool
	}
}

func main() {
	check := flag.Bool("check", false, "")
	flag.Parse()
	var table strings.Builder
	table.WriteString("| App | Turned off | macOS | Windows | Linux |\n|---|---|:-:|:-:|:-:|\n")
	for _, id := range []string{"windows", "chrome", "edge", "firefox", "brave", "vscode", "zed"} {
		data, err := os.ReadFile(filepath.Join("apps", id+".json"))
		if err != nil {
			log.Fatal(err)
		}
		var a app
		if err := json.Unmarshal(data, &a); err != nil {
			log.Fatal(err)
		}
		var names []string
		for _, s := range a.Switches {
			if s.Keep {
				continue
			}
			note := ""
			if s.OptIn != "" {
				note = " (with `--" + s.OptIn + "`)"
			}
			names = append(names, fmt.Sprintf("[%s](%s)%s", s.Name, s.Source, note))
		}
		row := fmt.Sprintf("| **%s**<br>`%s` | %s |", a.Name, a.ID, strings.Join(names, " · "))
		for _, goos := range []string{"darwin", "windows", "linux"} {
			if _, ok := a.Store[goos]; ok {
				row += " ✓ |"
			} else {
				row += "  |"
			}
		}
		table.WriteString(row + "\n")
	}
	const start, end = "<!-- table: go run ./tools/readme -->\n", "<!-- /table -->"
	for _, file := range []string{"README.md", "README.zh-CN.md"} {
		data, err := os.ReadFile(file)
		if err != nil {
			log.Fatal(err)
		}
		before, rest, ok := strings.Cut(string(data), start)
		_, after, ok2 := strings.Cut(rest, end)
		if !ok || !ok2 {
			log.Fatalf("%s has no table markers", file)
		}
		out := before + start + table.String() + end + after
		if out == string(data) {
			continue
		}
		if *check {
			log.Fatalf("%s is out of date. Run: go run ./tools/readme", file)
		}
		if err := os.WriteFile(file, []byte(out), 0o644); err != nil {
			log.Fatal(err)
		}
	}
}
