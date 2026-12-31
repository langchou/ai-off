package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"sort"
)

// On a Mac, browsers only follow a policy that comes from a configuration
// profile. ai-off writes one profile for all of them. macOS asks the user to
// approve it, and removing it undoes everything.

const profileID = "io.github.langchou.ai-off"

// readManagedPreferences returns what the installed profiles set for an app.
func readManagedPreferences(domain string) (map[string]any, error) {
	doc := map[string]any{}
	dir := "/Library/Managed Preferences"
	paths := []string{filepath.Join(dir, domain+".plist")}
	if u, err := user.Current(); err == nil {
		paths = append(paths, filepath.Join(dir, u.Username, domain+".plist"))
	}
	for _, p := range paths {
		if _, err := os.Stat(p); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		out, err := exec.Command("/usr/bin/plutil", "-convert", "json", "-o", "-", p).Output()
		if err != nil {
			return nil, fmt.Errorf("can't read %s", p)
		}
		var part map[string]any
		if err := json.Unmarshal(out, &part); err != nil {
			return nil, err
		}
		for k, v := range part {
			doc[k] = v
		}
	}
	return doc, nil
}

// buildProfile turns settings per preference domain into a .mobileconfig file.
func buildProfile(domains map[string]map[string]any, names map[string]string) []byte {
	var payloads []any
	for _, domain := range sortedKeys(domains) {
		p := map[string]any{
			"PayloadType":        domain,
			"PayloadIdentifier":  profileID + "." + domain,
			"PayloadUUID":        stableUUID(domain),
			"PayloadVersion":     1,
			"PayloadDisplayName": names[domain],
		}
		for k, v := range domains[domain] {
			p[k] = v
		}
		payloads = append(payloads, p)
	}
	var b bytes.Buffer
	b.WriteString(xml.Header)
	b.WriteString(`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n")
	b.WriteString(`<plist version="1.0">` + "\n")
	writePlist(&b, map[string]any{
		"PayloadType":         "Configuration",
		"PayloadVersion":      1,
		"PayloadIdentifier":   profileID,
		"PayloadUUID":         stableUUID(""),
		"PayloadScope":        "User",
		"PayloadDisplayName":  "ai-off",
		"PayloadDescription":  "Turns off AI features in your browsers. Remove this profile to turn them back on.",
		"PayloadOrganization": "github.com/langchou/ai-off",
		"PayloadContent":      payloads,
	}, "")
	b.WriteString("</plist>\n")
	return b.Bytes()
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func stableUUID(name string) string {
	h := sha256.Sum256([]byte(profileID + "/" + name))
	h[6], h[8] = h[6]&0x0f|0x50, h[8]&0x3f|0x80
	return fmt.Sprintf("%X-%X-%X-%X-%X", h[:4], h[4:6], h[6:8], h[8:10], h[10:16])
}

func writePlist(b *bytes.Buffer, v any, indent string) {
	b.WriteString(indent)
	switch v := v.(type) {
	case map[string]any:
		b.WriteString("<dict>\n")
		for _, k := range sortedKeys(v) {
			b.WriteString(indent + "\t<key>")
			_ = xml.EscapeText(b, []byte(k))
			b.WriteString("</key>\n")
			writePlist(b, v[k], indent+"\t")
		}
		b.WriteString(indent + "</dict>")
	case []any:
		b.WriteString("<array>\n")
		for _, item := range v {
			writePlist(b, item, indent+"\t")
		}
		b.WriteString(indent + "</array>")
	case bool:
		fmt.Fprintf(b, "<%t/>", v)
	case string:
		b.WriteString("<string>")
		_ = xml.EscapeText(b, []byte(v))
		b.WriteString("</string>")
	default:
		fmt.Fprintf(b, "<integer>%v</integer>", v)
	}
	b.WriteString("\n")
}
