package gear

import (
	"encoding/json"
	"os"
	"path/filepath"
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
