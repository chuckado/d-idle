package main

import (
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The container entrypoint (tester profile) and the launcher's BuildPlan describe the same processes. This test
// parses deploy/d2d-container/entrypoint.sh as text (no shell, no Docker) and fails when the two drift in a way that
// is not listed below. Each listed difference has a reason; fixing a drift or adding a reason is a decision, see
// docs/standalone-container.md.

const entrypointPath = "../../deploy/d2d-container/entrypoint.sh"

// entryOnlyEnv: exported by the tester profile, not part of the plan.
var entryOnlyEnv = map[string]string{
	"D2BOT_GOALS":             "the plan passes --goals instead (the entrypoint does both)",
	"D2BOT_WATCH_ACCESS_FILE": "container access file of the setup wizard (cmd/d2dsetup); the launcher stores access in didle.json",
}

// planOnlyEnv: set by the plan, not exported by the entrypoint.
var planOnlyEnv = map[string]string{
	"D2BOT_DATA":       "image ENV in Dockerfile.d2d",
	"D2D_USER_DIR":     "the launcher bundle keeps heroes in <data>/save; the container uses XDG_CONFIG_HOME",
	"DIDLE_BUNDLE_DIR": "bundle-only: selects the portable update adapter in d2bot; the container updates by image",
	"DIDLE_DATA":       "bundle-only: the data folder for the update adapter",
	"XDG_CONFIG_HOME":  "image ENV (the entrypoint only assigns it)",
	"XDG_DATA_HOME":    "image ENV (the entrypoint only assigns it)",
	"SDL_VIDEODRIVER":  "image ENV",
	"SDL_AUDIODRIVER":  "U: the image sets ALSOFT_DRIVERS=null, not SDL_AUDIODRIVER",
}

// differentValue: same variable, value differs by design (fixed published ports and the container paths versus
// per-start free loopback ports).
var differentValue = map[string]string{
	"D2BOT_WATCH_ADDR":        "container publishes 8891 on 0.0.0.0, the launcher picks a free loopback port",
	"D2BOT_WATCH_ANSWER_ADDR": "container 8892, the launcher a free port",
	"D2BOT_WATCH_ORIGIN":      "the container allows localhost:8891 origins, the launcher its picked port",
	"D2DVIEW_ADDR":            "container tap on 127.0.0.1:8893, the launcher a free port",
}

// entryOnlyBot: optional d2bot flags the entrypoint adds from env that the launcher has no setting for.
var entryOnlyBot = map[string]string{
	"--seed": "D2D_SEED (lab)", "--no-save": "D2D_NOSAVE (lab)", "--run-for": "D2BOT_RUN_HOURS (lab)",
}

func readEntrypoint(t *testing.T) string {
	t.Helper()
	b := readRepoFile(t, entrypointPath)
	var keep []string
	for _, l := range strings.Split(string(b), "\n") {
		if s := strings.TrimSpace(l); s != "" && !strings.HasPrefix(s, "#") {
			keep = append(keep, strings.TrimSpace(l))
		}
	}
	return strings.Join(keep, "\n")
}

var (
	reAssign  = regexp.MustCompile(`^([A-Z][A-Z0-9_]*)=(.*)$`)
	reFlag    = regexp.MustCompile(`^-{1,2}[a-z][a-z0-9-]+$`) // not -n, -z, -1 of the shell tests
	reDefault = regexp.MustCompile(`^\$\{[A-Z0-9_]+:-([^$}]*)\}$`)
)

// entryEnv returns the variables the entrypoint exports with their literal value, or the literal default of a
// `${X:-default}` form; "" marks a dynamic or bare export.
func entryEnv(script string) map[string]string {
	out := map[string]string{}
	for _, l := range strings.Split(script, "\n") {
		if !strings.Contains(l, "export ") {
			continue
		}
		l = l[strings.Index(l, "export ")+len("export "):]
		for _, tok := range strings.Fields(l) {
			if m := reAssign.FindStringSubmatch(tok); m != nil {
				v := m[2]
				if d := reDefault.FindStringSubmatch(v); d != nil {
					v = d[1]
				} else if strings.ContainsAny(v, "$`") {
					v = ""
				}
				out[m[1]] = v
			} else if regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`).MatchString(tok) {
				out[tok] = ""
			}
		}
	}
	return out
}

// entryFlags returns the flags of the line(s) that build a command, each with its literal value ("" when the next
// word is dynamic or absent). A line is selected by its prefix after an optional `args="$args ` wrapper.
func entryFlags(script string, prefixes ...string) map[string]string {
	out := map[string]string{}
	for _, l := range strings.Split(script, "\n") {
		hit := false
		for _, p := range prefixes {
			hit = hit || strings.Contains(l, p)
		}
		if !hit {
			continue
		}
		f := strings.Fields(strings.NewReplacer(`"`, " ", `'`, " ").Replace(l))
		for i, w := range f {
			if !reFlag.MatchString(w) {
				continue
			}
			v := ""
			if i+1 < len(f) && !strings.HasPrefix(f[i+1], "-") && !strings.ContainsAny(f[i+1], "$`") {
				v = f[i+1]
			}
			out[w] = v
		}
	}
	return out
}

func planFlags(args []string) map[string]string {
	out := map[string]string{}
	for i, w := range args {
		if !strings.HasPrefix(w, "-") {
			continue
		}
		v := ""
		if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
			v = args[i+1]
		}
		out[w] = v
	}
	return out
}

func keys(m map[string]string) []string {
	var k []string
	for x := range m {
		k = append(k, x)
	}
	sort.Strings(k)
	return k
}

func TestEntrypointDriftEnv(t *testing.T) {
	script := readEntrypoint(t)
	ent := entryEnv(script)
	if len(ent) < 10 {
		t.Fatalf("parsed only %v from the entrypoint: the parser no longer matches the script", keys(ent))
	}
	p, err := BuildPlan(testInput(true, nil))
	if err != nil {
		t.Fatal(err)
	}
	plan := map[string]string{}
	for _, e := range p.Bot.Env {
		k, v, _ := strings.Cut(e, "=")
		plan[k] = v
	}
	for k, v := range ent {
		pv, ok := plan[k]
		switch {
		case !ok:
			if _, known := entryOnlyEnv[k]; !known && k != "D2D_SOCK" && k != "D2D_BIN" && k != "D2D_DATA" {
				t.Errorf("DRIFT: the entrypoint exports %s, the launcher plan does not (add it to the plan or to entryOnlyEnv with a reason)", k)
			}
		case v != "" && pv != v:
			if _, known := differentValue[k]; !known && !strings.Contains(filepath.ToSlash(pv), "/") {
				t.Errorf("DRIFT: %s is %q in the entrypoint and %q in the plan", k, v, pv)
			}
		}
	}
	for k := range plan {
		if _, ok := ent[k]; ok {
			continue
		}
		if _, known := planOnlyEnv[k]; !known {
			t.Errorf("DRIFT: the plan sets %s, the entrypoint does not export it (add it to the entrypoint or to planOnlyEnv with a reason)", k)
		}
	}
	// a stale allowlist is drift too
	for k := range entryOnlyEnv {
		if _, ok := ent[k]; !ok {
			t.Errorf("entryOnlyEnv lists %s but the entrypoint no longer exports it", k)
		}
	}
	for k := range planOnlyEnv {
		if _, ok := plan[k]; !ok {
			t.Errorf("planOnlyEnv lists %s but the plan no longer sets it", k)
		}
	}
}

func TestEntrypointDriftFlags(t *testing.T) {
	script := readEntrypoint(t)
	c := 1
	live, err := BuildPlan(testInput(false, &c))
	if err != nil {
		t.Fatal(err)
	}
	in := testInput(false, &c)
	in.Realtime = false // the plan adds --d2d-args only for the lockstep lab clock
	lock, err := BuildPlan(in)
	if err != nil {
		t.Fatal(err)
	}

	bot := entryFlags(script, `args="`, `[ -z "$mflag" ] || args`, `|| args=`)
	pbot := planFlags(lock.Bot.Args)
	// --d2d-args is one word: the entrypoint sets it from D2D_MODE; the bundle's engine flags are checked below.
	delete(pbot, "--lockstep "+D2DArgs)
	delete(pbot, D2DArgs)
	for f, v := range bot {
		pv, ok := pbot[f]
		if !ok {
			if _, known := entryOnlyBot[f]; !known {
				t.Errorf("DRIFT: the entrypoint passes d2bot %s, the launcher does not", f)
			}
			continue
		}
		if v != "" && pv != "" && v != pv && f != "--addr" && f != "--char" && f != "--goals" && f != "--d2d-args" {
			t.Errorf("DRIFT: d2bot %s is %q in the entrypoint and %q in the plan", f, v, pv)
		}
	}
	for f := range pbot {
		if _, ok := bot[f]; !ok {
			t.Errorf("DRIFT: the launcher passes d2bot %s, the entrypoint does not", f)
		}
	}

	// The bundle ships the item and vault verbs and --vault-pay (user decision 2026-12-08), never the lab flags.
	if D2DArgs != "--item-verbs --vault-verbs --vault-pay --read-combat" {
		t.Errorf("bundle d2d args %q, want the item verbs, vault verbs and vault pay", D2DArgs)
	}
	for _, f := range []string{"--lab-verbs", "--no-save", "--respec-verb"} {
		if strings.Contains(strings.Join(live.Bot.Args, " "), f) {
			t.Errorf("the bundle passes %s", f)
		}
	}
	if strings.Contains(strings.Join(live.Bot.Args, " "), "--lockstep") {
		t.Errorf("the realtime bundle passes --lockstep")
	}

	// the tap: the entrypoint line plus the tester's -jpeg
	tap := entryFlags(script, "d2dview -addr", `tapjpeg="`)
	delete(tap, "-fps") // examples inside the D2DVIEW_FLAGS note, not flags the entrypoint passes
	delete(tap, "-feed")
	ptap := planFlags(live.Tap.Args)
	// The app turns the video knobs on (card viewerfps2); the container sets them through D2DVIEW_FLAGS instead.
	delete(ptap, "-fps")
	delete(ptap, "-feed")
	delete(ptap, "-frame-backoff") // card uigo: the app's 25 fps needs 2x, the container keeps the default
	for f := range tap {
		if _, ok := ptap[f]; !ok {
			t.Errorf("DRIFT: the entrypoint passes d2dview %s, the launcher does not", f)
		}
	}
	for f := range ptap {
		if _, ok := tap[f]; !ok {
			t.Errorf("DRIFT: the launcher passes d2dview %s, the entrypoint does not", f)
		}
	}
}

// The parser itself: a changed script must be noticed, not silently ignored.
func TestEntrypointDriftDetects(t *testing.T) {
	s := "\texport D2BOT_LADDER=1 D2BOT_NEW=${D2BOT_NEW:-2}\nexport D2BOT_GOALS\n"
	got := entryEnv(s)
	if got["D2BOT_LADDER"] != "1" || got["D2BOT_NEW"] != "2" {
		t.Errorf("%v", got)
	}
	if _, ok := got["D2BOT_GOALS"]; !ok {
		t.Errorf("bare export missed: %v", got)
	}
	f := entryFlags(`args="$args --d2d-nice 0 --toggle a=b --addr ${X}"`, `args="`)
	if f["--d2d-nice"] != "0" || f["--toggle"] != "a=b" {
		t.Errorf("%v", f)
	}
}
