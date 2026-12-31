package main

import (
	"testing"

	"golang.org/x/sys/windows/registry"
)

func TestUndoRestoresTheRegistry(t *testing.T) {
	tempHome(t)
	const base = `SOFTWARE\ai-off-test`
	t.Cleanup(func() {
		for _, k := range []string{`\new\a\b`, `\new\a`, `\new`, `\old`, ``} {
			_ = registry.DeleteKey(registry.CURRENT_USER, base+k)
		}
	})
	if err := writeRegistry(`HKCU\`+base+`\old`, "Had", 7.0); err != nil {
		t.Fatal(err)
	}
	settings := []setting{
		{Kind: "registry", Where: `HKCU\` + base + `\old`, Key: "Had", Value: 1.0},
		{Kind: "registry", Where: `HKCU\` + base + `\old`, Key: "Off", Value: false},
		{Kind: "registry", Where: `HKCU\` + base + `\new\a\b`, Key: "Value", Value: "blocked"},
	}
	applyAll(t, "chrome", settings...)
	undoAll(t)
	if v, ok, err := readRegistry(`HKCU\`+base+`\old`, "Had"); v != 7.0 || !ok || err != nil {
		t.Errorf("Had is %v %v %v", v, ok, err)
	}
	if _, ok, _ := readRegistry(`HKCU\`+base+`\old`, "Off"); ok {
		t.Error("Off is still there")
	}
	if k, err := registry.OpenKey(registry.CURRENT_USER, base+`\new`, registry.QUERY_VALUE); err == nil {
		k.Close()
		t.Error("the keys that ai-off made are still there")
	}
}
