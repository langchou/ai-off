// ai-off turns off the AI features that apps switch on by themselves, with
// the switches their vendors document.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"time"
)

var version = "dev"

const usage = `ai-off turns off the AI features in your apps.

  ai-off              show what is on, then ask before turning it off
  ai-off chrome edge  only these apps
  ai-off status       show what is on, change nothing
  ai-off undo         put everything back
  ai-off list         every switch ai-off knows, and where it is documented
  ai-off profile      print the Mac configuration profile, for managed Macs

Options:
  --except LIST       leave these apps alone, for example --except vscode,zed
  --recall            also stop Recall on Windows. This deletes its snapshots
  --yes               don't ask
  --version           print the version
`

type paint struct{ on bool }

func (p paint) c(code, s string) string {
	if !p.on {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}
func (p paint) bold(s string) string  { return p.c("1", s) }
func (p paint) dim(s string) string   { return p.c("2", s) }
func (p paint) red(s string) string   { return p.c("31", s) }
func (p paint) green(s string) string { return p.c("32", s) }

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

type options struct {
	yes, recall bool
	except      string
	apps        []string
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "ai-off:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	var o options
	flags := flag.NewFlagSet("ai-off", flag.ContinueOnError)
	flags.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	flags.BoolVar(&o.yes, "yes", false, "")
	flags.BoolVar(&o.yes, "y", false, "")
	flags.BoolVar(&o.recall, "recall", false, "")
	flags.StringVar(&o.except, "except", "", "")
	showVersion := flags.Bool("version", false, "")
	// Options may come before or after the app names.
	var names []string
	for {
		if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
			return nil
		} else if err != nil {
			return errors.New("see ai-off --help")
		}
		if args = flags.Args(); len(args) == 0 {
			break
		}
		names, args = append(names, args[0]), args[1:]
	}
	if *showVersion {
		// A build from go install has no version of its own, but Go knows it.
		if info, ok := debug.ReadBuildInfo(); ok && version == "dev" && info.Main.Version != "" {
			version = info.Main.Version
		}
		fmt.Println("ai-off", version)
		return nil
	}
	apps, err := loadApps()
	if err != nil {
		return err
	}
	p := paint{isTerminal(os.Stdout) && os.Getenv("NO_COLOR") == ""}
	command := "apply"
	if len(names) > 0 && slices.Contains([]string{"status", "undo", "list", "profile", "help"}, names[0]) {
		command, names = names[0], names[1:]
	}
	o.apps = names
	if err := checkNames(apps, append(names, splitList(o.except)...)); err != nil {
		return err
	}
	switch command {
	case "help":
		fmt.Print(usage)
		return nil
	case "list":
		return list(p, apps)
	case "undo":
		return undo(p, apps, o)
	case "profile":
		return printProfile(apps, o)
	}
	return scan(p, apps, o, command == "status")
}

func splitList(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' })
}

func checkNames(apps []App, names []string) error {
	var ids []string
	for _, a := range apps {
		ids = append(ids, a.ID)
	}
	for _, n := range names {
		if !slices.Contains(ids, n) {
			return fmt.Errorf("unknown app or command %q. The apps are %s", n, strings.Join(ids, ", "))
		}
	}
	return nil
}

func (o options) includes(id string) bool {
	return (len(o.apps) == 0 || slices.Contains(o.apps, id)) && !slices.Contains(splitList(o.except), id)
}

func (o options) allows(s Switch) bool { return s.OptIn == "" || (s.OptIn == "recall" && o.recall) }

// found is an installed app and the settings that aren't off yet.
type found struct {
	app  App
	spec StoreSpec
	todo []setting
	on   []Switch
	err  error
}

func inspect(apps []App, o options) (out []found) {
	for _, a := range apps {
		spec, ok := a.Store[runtime.GOOS]
		if !ok || !o.includes(a.ID) || !a.installedOn(runtime.GOOS) {
			continue
		}
		f := found{app: a, spec: spec}
		for _, sw := range a.Switches {
			if !o.allows(sw) {
				continue
			}
			s := sw.setting(spec)
			off, err := s.isOff()
			if err != nil {
				f.err = err
				break
			}
			if !off {
				f.todo = append(f.todo, s)
				if !sw.Keep {
					f.on = append(f.on, sw)
				}
			}
		}
		out = append(out, f)
	}
	return out
}

func scan(p paint, apps []App, o options, statusOnly bool) error {
	all := inspect(apps, o)
	if len(all) == 0 {
		fmt.Println("None of the apps that ai-off knows are installed here.")
	}
	fmt.Println()
	total := 0
	for _, f := range all {
		switch {
		case f.err != nil:
			fmt.Printf("  %s  %s\n", p.bold(f.app.Name), p.red("skipped: "+f.err.Error()))
		case len(f.on) == 0:
			fmt.Printf("  %s  %s\n", p.bold(f.app.Name), p.green("off"))
		default:
			fmt.Println("  " + p.bold(f.app.Name))
			for _, sw := range f.on {
				fmt.Printf("    %s %s\n", p.red("●"), sw.Name)
			}
			total += len(f.on)
		}
	}
	printManual(p, o)
	if total == 0 {
		fmt.Println("\nNothing left to turn off.")
		return nil
	}
	if statusOnly {
		fmt.Printf("\n%d not turned off. Run %s to turn them off.\n", total, p.bold("ai-off"))
		return nil
	}
	for _, f := range all {
		for _, sw := range f.on {
			if sw.Warning != "" {
				fmt.Printf("\n%s %s\n", p.red("Careful:"), sw.Warning)
			}
		}
	}
	if !o.yes {
		if !isTerminal(os.Stdin) {
			fmt.Printf("\n%d not turned off. Run ai-off --yes to turn them off.\n", total)
			return nil
		}
		if !confirm(fmt.Sprintf("\nTurn off these %d? [y/N] ", total)) {
			fmt.Println("Nothing changed.")
			return nil
		}
	}
	return turnOff(p, all)
}

func confirm(question string) bool {
	fmt.Print(question)
	answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes"
}

func turnOff(p paint, all []found) error {
	st, err := loadState()
	if err != nil {
		return err
	}
	fmt.Println()
	failed, needsAdmin := 0, false
	var profile []found
	var after []string
	for _, f := range all {
		if f.err != nil || len(f.todo) == 0 {
			continue
		}
		if f.spec.Type == "profile" {
			profile = append(profile, f)
			continue
		}
		if err := apply(st, f.app.ID, f.todo); err != nil {
			failed++
			if runtime.GOOS == "windows" && errors.Is(err, fs.ErrPermission) {
				needsAdmin = true
				fmt.Printf("  %s %s  needs Administrator\n", p.red("✗"), f.app.Name)
			} else {
				fmt.Printf("  %s %s  %v\n", p.red("✗"), f.app.Name, err)
			}
			continue
		}
		fmt.Printf("  %s %s\n", p.green("✓"), f.app.Name)
		if f.app.After != "" {
			after = append(after, f.app.After)
		}
	}
	if len(profile) > 0 {
		installed, err := installProfile(p, st, profile)
		if err != nil {
			return err
		}
		if installed {
			for _, f := range profile {
				after = append(after, f.app.After)
			}
		}
	}
	if len(after) > 0 {
		fmt.Println()
		for _, a := range after {
			fmt.Println("  " + a)
		}
	}
	if needsAdmin {
		fmt.Println("\nOpen Terminal as Administrator and run ai-off again for the rest.")
	}
	if failed > 0 {
		return fmt.Errorf("%d of the apps could not be changed", failed)
	}
	fmt.Printf("\nChanged your mind? %s puts everything back.\n", p.bold("ai-off undo"))
	return nil
}

// installProfile writes the Mac profile and waits for the user to approve it.
func installProfile(p paint, st *state, apps []found) (bool, error) {
	for _, f := range apps {
		values, err := f.app.profileValues()
		if err != nil {
			return false, err
		}
		st.Profile[f.app.ID] = map[string]map[string]any{f.spec.Domain: values}
	}
	if err := openProfile(st); err != nil {
		return false, err
	}
	fmt.Println("  Your browsers need one approval from you:")
	fmt.Println("  System Settings > General > Device Management > ai-off > Install")
	if !isTerminal(os.Stdin) {
		return false, nil
	}
	fmt.Print(p.dim("  Waiting. Press Control-C if you want to do it later. "))
	for range 300 {
		time.Sleep(time.Second)
		done := true
		for _, f := range apps {
			for _, s := range f.todo {
				if off, err := s.isOff(); err != nil || !off {
					done = false
				}
			}
		}
		if done {
			fmt.Println()
			for _, f := range apps {
				fmt.Printf("  %s %s\n", p.green("✓"), f.app.Name)
			}
			return true, nil
		}
	}
	fmt.Println("\n  Not approved yet. Run ai-off status after you approve it.")
	return false, nil
}

// profileValues is everything the Mac profile sets for one app.
func (a App) profileValues() (map[string]any, error) {
	values := map[string]any{}
	for k, v := range a.Store["darwin"].Always {
		values[k] = v
	}
	for _, sw := range a.Switches {
		if err := assign(values, sw.Key, sw.Value); err != nil {
			return nil, err
		}
	}
	return values, nil
}

func printProfile(apps []App, o options) error {
	domains, names := map[string]map[string]any{}, map[string]string{}
	for _, a := range apps {
		spec := a.Store["darwin"]
		if spec.Type != "profile" || !o.includes(a.ID) {
			continue
		}
		values, err := a.profileValues()
		if err != nil {
			return err
		}
		domains[spec.Domain], names[spec.Domain] = values, a.Name
	}
	_, err := os.Stdout.Write(buildProfile(domains, names))
	return err
}

func openProfile(st *state) error {
	apps, err := loadApps()
	if err != nil {
		return err
	}
	domains, names := map[string]map[string]any{}, map[string]string{}
	for _, a := range apps {
		for domain, values := range st.Profile[a.ID] {
			domains[domain], names[domain] = values, a.Name
		}
	}
	dir, err := stateDir()
	if err != nil {
		return err
	}
	if err := st.save(); err != nil {
		return err
	}
	file := filepath.Join(dir, "ai-off.mobileconfig")
	if err := writeFile(file, buildProfile(domains, names)); err != nil {
		return err
	}
	if err := exec.Command("/usr/bin/open", file).Run(); err != nil {
		return fmt.Errorf("can't open %s: %w", file, err)
	}
	_ = exec.Command("/usr/bin/open", "x-apple.systempreferences:com.apple.Profiles-Settings.extension").Run()
	return nil
}

func printManual(p paint, o options) {
	items, err := loadManual()
	if err != nil || len(o.apps) > 0 {
		return
	}
	first := true
	for _, m := range items {
		if !slices.Contains(m.OS, runtime.GOOS) {
			continue
		}
		if first {
			fmt.Println("\n  " + p.bold("By hand") + p.dim("  only the app itself can change these, if you use it"))
			first = false
		}
		fmt.Printf("    %s %s\n      %s\n", p.dim("○"), m.Name, p.dim(m.Steps))
	}
}

func list(p paint, apps []App) error {
	for _, a := range apps {
		fmt.Printf("\n%s  %s\n", p.bold(a.Name), p.dim(a.ID))
		for _, sw := range a.Switches {
			fmt.Printf("  %s\n    %s = %v\n    %s\n", sw.Name, sw.Key, sw.Value, p.dim(sw.Source))
		}
	}
	items, err := loadManual()
	if err != nil {
		return err
	}
	fmt.Println("\n" + p.bold("By hand"))
	for _, m := range items {
		fmt.Printf("  %s (%s)\n    %s\n    %s\n", m.Name, strings.Join(m.OS, ", "), m.Steps, p.dim(m.Source))
	}
	return nil
}

func undo(p paint, apps []App, o options) error {
	st, err := loadState()
	if err != nil {
		return err
	}
	names := map[string]string{}
	for _, a := range apps {
		names[a.ID] = a.Name
	}
	if len(st.Changes) == 0 && len(st.Profile) == 0 {
		fmt.Println("ai-off hasn't changed anything here.")
		return nil
	}
	failed := 0
	bad := map[string]bool{}
	var order []string
	var left []change
	// Newest first, so that nested values come off in the right order.
	for i := len(st.Changes) - 1; i >= 0; i-- {
		c := st.Changes[i]
		if !o.includes(c.App) {
			left = append(left, c)
			continue
		}
		if !slices.Contains(order, c.App) {
			order = append(order, c.App)
		}
		done, err := st.revert(c)
		switch {
		case err != nil:
			failed++
			bad[c.App] = true
			left = append(left, c)
			fmt.Printf("  %s %s  %v\n", p.red("✗"), names[c.App], err)
		case !done:
			fmt.Printf("  %s %s  %s was changed since, so it stays as it is\n", p.dim("○"), names[c.App], c.Key)
		}
	}
	slices.Reverse(left)
	st.Changes = left
	for _, id := range order {
		if !bad[id] {
			fmt.Printf("  %s %s\n", p.green("✓"), names[id])
		}
	}
	if err := undoProfile(p, st, o, names); err != nil {
		return err
	}
	if err := st.save(); err != nil {
		return err
	}
	if failed > 0 {
		if runtime.GOOS == "windows" {
			fmt.Println("\nIf access was denied, open Terminal as Administrator and run ai-off undo again.")
		}
		return errors.New("some settings are not back yet")
	}
	fmt.Println("\nDone. Restart the apps to see the change.")
	return nil
}

func undoProfile(p paint, st *state, o options, names map[string]string) error {
	var ids []string
	for _, id := range sortedKeys(st.Profile) {
		if o.includes(id) {
			ids = append(ids, id)
			delete(st.Profile, id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	if len(st.Profile) > 0 {
		// The profile stays for the other apps, with less in it.
		fmt.Println("  Approve the smaller profile in System Settings > General > Device Management")
		return openProfile(st)
	}
	out, err := exec.Command("/usr/bin/profiles", "remove", "-identifier", profileID).CombinedOutput()
	if dir, derr := stateDir(); derr == nil {
		_ = os.Remove(filepath.Join(dir, "ai-off.mobileconfig"))
	}
	if err != nil {
		fmt.Printf("  %s\n", p.dim(strings.TrimSpace(string(out))))
		fmt.Println("  Remove the ai-off profile in System Settings > General > Device Management")
		_ = exec.Command("/usr/bin/open", "x-apple.systempreferences:com.apple.Profiles-Settings.extension").Run()
		return nil
	}
	for _, id := range ids {
		fmt.Printf("  %s %s\n", p.green("✓"), names[id])
	}
	return nil
}
