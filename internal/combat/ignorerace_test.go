package combat

import (
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

type fixedClock struct{ t time.Time }

func (c fixedClock) Now() time.Time        { return c.t }
func (c fixedClock) Sleep(d time.Duration) {}

// IsIgnored runs on the ether goroutine while the fight loop writes the ignore memory (ignore, IgnoreFor, ForgetIgnored):
// the map must be guarded (go test -race). The memory is class independent; both classes run it with their own monster ids.
// The test needs no game tables, so it never skips.
func TestIgnoreRaceReadersVsWriters(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		t.Run(class.String(), func(t *testing.T) {
			tune := env.DefaultTuning()
			f := &Fighter{e: &env.Env{
				ID: "test", Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Tune: &tune,
				Clock: fixedClock{time.Unix(1_000_000, 0)},
			}}
			stop := make(chan struct{})
			var wg sync.WaitGroup
			for r := 0; r < 3; r++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for {
						select {
						case <-stop:
							return
						default:
						}
						for id := uint32(1); id <= 8; id++ {
							f.IsIgnored(id, 20)
						}
						f.IgnoredTargets()
					}
				}()
			}
			for i := 0; i < 2000; i++ {
				id := uint32(1 + i%8)
				st := newFightState()
				tg := Target{Unit: d2.Unit{ID: id, Class: 100 + int(class)}, Name: "m", Dist: 20}
				f.ignore(st, tg, IgnoreNoProgress, "race")
				f.IgnoreFor(id, time.Minute)
				if i%50 == 0 {
					f.ForgetIgnored()
				}
			}
			close(stop)
			wg.Wait()
		})
	}
}
