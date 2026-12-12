package gear

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// A reader must never see a half-written table while extractors rewrite the cache (the 2026-12 void run).
func TestWriteTablesConcurrentReader(t *testing.T) {
	dir := t.TempDir()
	if err := writeTables(fixtureRead, TablesStamp{Schema: tablesSchema}, dir); err != nil {
		t.Fatal(err)
	}
	var stop atomic.Bool
	var bad atomic.Value
	var rd sync.WaitGroup
	rd.Add(1)
	go func() {
		defer rd.Done()
		for !stop.Load() {
			for _, n := range []string{"armor.json", "gear.json"} {
				b, err := os.ReadFile(filepath.Join(dir, n))
				if err == nil && !json.Valid(b) {
					bad.Store(n + ": invalid JSON")
					return
				}
			}
		}
	}()
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 150 && bad.Load() == nil; j++ {
				if err := writeTables(fixtureRead, TablesStamp{Schema: tablesSchema}, dir); err != nil {
					bad.Store(err.Error())
				}
			}
		}()
	}
	wg.Wait()
	stop.Store(true)
	rd.Wait()
	if v := bad.Load(); v != nil {
		t.Fatal(v)
	}
}

func TestEnsureTablesSerialisesAndRechecks(t *testing.T) {
	dir := t.TempDir()
	var runs, active, overlap atomic.Int32
	current := func() bool { _, err := os.Stat(filepath.Join(dir, "stamp.json")); return err == nil }
	extract := func() error {
		runs.Add(1)
		if active.Add(1) > 1 {
			overlap.Add(1)
		}
		time.Sleep(30 * time.Millisecond)
		err := writeTables(fixtureRead, TablesStamp{Schema: tablesSchema}, dir)
		active.Add(-1)
		return err
	}
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := ensureTables(dir, current, extract); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if runs.Load() != 1 || overlap.Load() != 0 {
		t.Fatalf("extract ran %d times, %d overlaps; want 1, 0", runs.Load(), overlap.Load())
	}
}

// variantRead is fixtureRead with one gear value and one armor value set from v, so each extraction version has a
// distinguishable gear.json / armor.json pair.
func variantRead(v int) func(string) ([]byte, error) {
	return func(name string) ([]byte, error) {
		b, err := fixtureRead(name)
		s := string(b)
		switch name {
		case "weapons":
			s = strings.Replace(s, "\t3\t0\t0\t0\t55\t0", fmt.Sprintf("\t3\t0\t0\t0\t%d\t0", 1000+v), 1)
		case "armor":
			s = strings.Replace(s, "\t10\t20\t30\t4", fmt.Sprintf("\t%d\t20\t30\t4", 2000+v), 1)
		}
		return []byte(s), err
	}
}

// Lockless readers must never pair one extraction's gear.json with another's armor.json (review 2026-12-12 item 3).
func TestLoadTablesPairConsistentWhileExtracting(t *testing.T) {
	dir := t.TempDir()
	if err := writeTables(variantRead(0), TablesStamp{Schema: tablesSchema}, dir); err != nil {
		t.Fatal(err)
	}
	var stop atomic.Bool
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for v := 1; !stop.Load(); v++ {
			if err := writeTables(variantRead(v%2), TablesStamp{Schema: tablesSchema}, dir); err != nil {
				t.Error(err)
				return
			}
		}
	}()
	defer func() { stop.Store(true); wg.Wait() }()
	for i := 0; i < 400; i++ {
		tab, armorTab = table{}, nil
		if err := loadTables("", dir); err != nil {
			t.Fatal(err)
		}
		g, a := tab.Bases["s01"].Cost-1000, armorTab["a01"].MinAC-2000
		if g != a {
			t.Fatalf("read %d: gear version %d with armor version %d", i, g, a)
		}
	}
}

// A killed extractor's leftover temp files are removed at the start of the next extraction, and only those.
func TestExtractRemovesStaleTmp(t *testing.T) {
	dir := t.TempDir()
	stale := filepath.Join(dir, "gear.json"+tmpMark+"123")
	other := filepath.Join(dir, "gear.json.keep")
	for _, p := range []string{stale, other} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	removeStaleTmp(dir)
	if _, err := os.Stat(stale); err == nil {
		t.Error("stale temp file kept")
	}
	if _, err := os.Stat(other); err != nil {
		t.Error("unrelated file removed")
	}
}

// An old-format stamp (no pair hashes) is stale: N concurrent starts re-extract exactly once and the new stamp has
// the hashes (review 2026-12-12 round 3, item 1).
func TestOldStampReextractsOnce(t *testing.T) {
	dir := t.TempDir()
	if err := writeTables(fixtureRead, TablesStamp{Schema: tablesSchema}, dir); err != nil {
		t.Fatal(err)
	}
	old, _ := json.Marshal(map[string]any{"schema": tablesSchema, "sizes": map[string]int64{}, "sha256": map[string]string{}})
	if err := os.WriteFile(filepath.Join(dir, "stamp.json"), old, 0o644); err != nil {
		t.Fatal(err)
	}
	if TablesCurrent("any", dir) {
		t.Fatal("old stamp counted as current")
	}
	var runs atomic.Int32
	current := func() bool { _, ok := freshStamp(dir); return ok }
	extract := func() error {
		runs.Add(1)
		return writeTables(fixtureRead, TablesStamp{Schema: tablesSchema}, dir)
	}
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := ensureTables(dir, current, extract); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	st, ok := freshStamp(dir)
	if runs.Load() != 1 || !ok || st.GearSHA256 == "" || st.ArmorSHA256 == "" {
		t.Fatalf("runs %d, fresh %v, stamp %+v; want 1 extraction and hashes", runs.Load(), ok, st)
	}
}

// A mismatched pair is retried until the (fake) deadline and then reported, never returned.
func TestReadPairGivesUpOnMismatch(t *testing.T) {
	dir := t.TempDir()
	if err := writeTables(variantRead(0), TablesStamp{Schema: tablesSchema}, dir); err != nil {
		t.Fatal(err)
	}
	other, _ := json.Marshal(map[string]any{"armor": []int{}})
	if err := os.WriteFile(filepath.Join(dir, "armor.json"), other, 0o644); err != nil {
		t.Fatal(err)
	}
	now := time.Unix(0, 0)
	sleeps := 0
	oldNow, oldSleep := pairNow, pairSleep
	pairNow = func() time.Time { return now }
	pairSleep = func(d time.Duration) { sleeps++; now = now.Add(d) }
	defer func() { pairNow, pairSleep = oldNow, oldSleep }()
	gb, ab, err := readPair(dir)
	if err != errPairMismatch || gb != nil || ab != nil || sleeps == 0 {
		t.Fatalf("got err %v, %d/%d bytes, %d sleeps; want errPairMismatch, no data, retries", err, len(gb), len(ab), sleeps)
	}
}
