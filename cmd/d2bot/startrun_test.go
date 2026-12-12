package main

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/d2dctl/fake"
	"d2lod-bot/internal/data"
)

// A subtest that returns right after the start (as a t.Fatal would) must still find its loop joined: the hook holds
// the loop for 150 ms after cancel, so a missing join leaves `finished` false when the subtest returns.
func TestStartRunJoinsBeforeTheDirsGo(t *testing.T) {
	var finished atomic.Bool
	t.Run("stub", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		startRun(t, cancel, func() error {
			<-ctx.Done()
			time.Sleep(150 * time.Millisecond)
			finished.Store(true)
			return nil
		})
	})
	if !finished.Load() {
		t.Fatal("startRun returned before the loop did")
	}

	finished.Store(false)
	t.Run("runD2D", func(t *testing.T) {
		dir := t.TempDir()
		srv, err := fake.New(filepath.Join(dir, "d.sock"), fake.Sample(), fake.Options{})
		if err != nil {
			t.Fatal(err)
		}
		defer srv.Close()
		dataDir, _ := os.MkdirTemp("", "d2dbotdata")
		t.Cleanup(func() { os.RemoveAll(dataDir) })
		cache := synthTables(t)
		old := openTables
		openTables = func(string, string) (*data.DB, error) { return data.Load(cache) }
		defer func() { openTables = old }()
		seen := make(chan struct{}, 1)
		seeDeps = func(bot.Deps) {
			select {
			case seen <- struct{}{}:
			default:
			}
			time.Sleep(150 * time.Millisecond) // holds runD2D past the cancel
		}
		defer func() { seeDeps = nil }()
		o := options{attach: true, data: dataDir, addr: "127.0.0.1:0", instance: "t", goalSpec: "farm:Blood Moor", gameDir: "synthetic",
			d2d: d2dOptions{backend: "d2d", sock: filepath.Join(dir, "d.sock"), class: -1, attach: true}}
		ctx, cancel := context.WithCancel(context.Background())
		startRun(t, cancel, func() error {
			err := runD2D(ctx, o, slog.New(slog.NewTextHandler(io.Discard, nil)))
			finished.Store(true)
			return err
		})
		select {
		case <-seen:
		case <-time.After(60 * time.Second):
			t.Fatal("deps were never assembled")
		}
	})
	if !finished.Load() {
		t.Fatal("runD2D still running after its test's cleanups")
	}

	finished.Store(false)
	t.Run("runSim", func(t *testing.T) {
		o := options{sim: true, data: t.TempDir(), addr: "127.0.0.1:0", instance: "t", simSpeed: 50, simSeed: 1}
		ctx, cancel := context.WithCancel(context.Background())
		startRun(t, cancel, func() error {
			err := runSim(ctx, o, slog.New(slog.NewTextHandler(io.Discard, nil)))
			finished.Store(true)
			return err
		})
		time.Sleep(300 * time.Millisecond) // let it start writing
	})
	if !finished.Load() {
		t.Fatal("runSim still running after its test's cleanups")
	}
}
