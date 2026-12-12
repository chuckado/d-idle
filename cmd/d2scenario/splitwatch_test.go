package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/scenario"
	"d2lod-bot/internal/splits/snap"
)

func TestSplitWatchCapturesAndStops(t *testing.T) {
	d := t.TempDir()
	save, root, trace := filepath.Join(d, "save"), filepath.Join(d, "snaps"), filepath.Join(d, "r.bot.log")
	os.MkdirAll(save, 0o755)
	os.WriteFile(filepath.Join(save, "Pgx.d2s"), []byte("hero-bytes"), 0o644)
	os.WriteFile(filepath.Join(save, "Pgx.key"), []byte("key"), 0o644)
	var log bytes.Buffer
	stopped := 0
	w := newSplitWatch(trace, save, root, snap.Meta{Run: "r_Paladin_1", Class: "Paladin", Hero: "Pgx", Label: "EARNED", Seed: 1}, "blood_raven", func() { stopped++ }, &log)
	lines := `{"msg":"minute"}
{"msg":"split","id":"den","diff":0,"pre":true,"saved":false,"min":0,"clvl":20}
{"msg":"split","id":"den","diff":0,"pre":false,"saved":true,"min":36,"clvl":5}
{"msg":"split","id":"cain","diff":0,"pre":false,"saved":false,"min":50,"clvl":8}
`
	os.WriteFile(trace, []byte(lines+`{"msg":"split","id":"blood_ra`), 0o644) // a half-written last line waits
	w.Poll()
	if len(w.Captured) != 1 || stopped != 0 {
		t.Fatalf("captured %v stopped %d, log %s", w.Captured, stopped, log.String())
	}
	f, _ := os.OpenFile(trace, os.O_APPEND|os.O_WRONLY, 0o644)
	f.WriteString(`ven","diff":0,"pre":false,"saved":true,"min":90,"clvl":11}` + "\n")
	f.Close()
	w.Poll()
	w.Poll() // never twice
	if len(w.Captured) != 2 || stopped != 1 || w.Stopped != "blood_raven" {
		t.Fatalf("captured %v stopped %d %q, log %s", w.Captured, stopped, w.Stopped, log.String())
	}
	m, err := snap.ReadManifest(root, w.Captured[1])
	if err != nil || m.Clvl != 11 || m.GameMin != 90 || m.LagMin != 0 || m.Label != "EARNED" || m.Split != "blood_raven" {
		t.Fatalf("manifest %+v %v", m, err)
	}
	if !strings.Contains(log.String(), "saved=false: no snapshot") {
		t.Fatalf("a saved=false split must say it took no snapshot: %s", log.String())
	}
}

func TestRunLabelInheritsStagedProvenance(t *testing.T) {
	// a CHEATED source stays CHEATED for the resumed run; a played clone is EARNED
	for _, c := range []struct{ prov, want string }{{"created", "CHEATED"}, {"lab-played", "EARNED"}, {"setup-equipped", "SETUP-EQUIPPED"}} {
		setup, err := scenarioProv(c.prov)
		if err != nil {
			t.Fatal(err)
		}
		if got := runLabel([]string{"EARNED"}, stagedFor(setup)); got != c.want {
			t.Errorf("%s: label %s, want %s", c.prov, got, c.want)
		}
	}
}

func scenarioProv(p string) (string, error) { return scenario.ProvenanceSetup(p) }

func stagedFor(setup string) scenario.StagedSave {
	return scenario.StagedSave{Key: "k", Setup: setup, SHA256: strings.Repeat("a", 64)}
}

func TestSplitStopResultRecordsLedgerCount(t *testing.T) {
	tr := filepath.Join(t.TempDir(), "x.bot.log")
	if err := os.WriteFile(tr, []byte(stopLog), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{0, 1, 4, -1} {
		res := splitStopResult(tr, "act2_entry", n, scenario.Result{})
		if res.Status != scenario.Blocked || res.Cause != scenario.CauseHarness || res.State == nil || res.State.WritesAfterStart != n {
			t.Fatalf("n=%d: %+v", n, res)
		}
		if !strings.Contains(res.Reason, "after split act2_entry") || !strings.Contains(res.Reason, "writes after start: "+writesText(n)) {
			t.Errorf("n=%d reason %q", n, res.Reason)
		}
		b, err := json.Marshal(res)
		if err != nil || !strings.Contains(string(b), fmt.Sprintf(`"writes_after_start":%d`, n)) {
			t.Errorf("n=%d json %s %v", n, b, err)
		}
	}
}
