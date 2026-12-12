package bot

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
)

func probeRig(t *testing.T) (*rig, *bytes.Buffer) {
	t.Helper()
	q := &fakeQuests{}
	q.v.WPs = map[int]bool{}
	g := campaignRig(t, q, 16)
	var buf bytes.Buffer
	g.e.Log = slog.New(slog.NewTextHandler(&buf, nil))
	return g, &buf
}

func lines(buf *bytes.Buffer, prefix string) int { return strings.Count(buf.String(), "msg=\""+prefix) }

// A touch that finds no waypoint in reach logs its reason once per area per game; an activation logs the hero's state
// once. The mover is called the same number of times as without the probes (the old test pins that).
func TestWaypointProbeLines(t *testing.T) {
	g, buf := probeRig(t)
	tm := &toucherMover{fakeMover: g.mover}
	g.r.d.Mover = tm
	g.w.set(func(w *world) { w.area = 3 })
	g.r.poll()
	for i := 0; i < 3; i++ {
		clear(g.r.loop.wp.next)
		g.r.touchWaypointHere(context.Background())
	}
	if n := lines(buf, "waypoint: touch skipped area=3 reason=waypoint not within"); n != 1 {
		t.Fatalf("skip lines %d: %s", n, buf)
	}
	tm.touched = true
	clear(g.r.loop.wp.next)
	g.r.touchWaypointHere(context.Background())
	if n := lines(buf, "waypoint: active area=3 at clvl=16 potions=4 gold="); n != 1 {
		t.Fatalf("active lines %d: %s", n, buf)
	}
	g.r.touchWaypointHere(context.Background())
	if lines(buf, "waypoint: active") != 1 {
		t.Fatalf("second activation line: %s", buf)
	}
}

// The entry line appears once per area and verdict, names the branch, and the guard result is the one hopGuardWhy gives.
func TestRoadEntryProbeOnceNoDecisionChange(t *testing.T) {
	for _, class := range []d2.Class{0, d2.Paladin} {
		g, buf := probeRig(t)
		g.w.set(func(w *world) { w.area = 27; w.class = class })
		g.r.poll()
		s := g.r.latest()
		want := g.r.hopGuardWhy(s, 28, 27)
		var first error
		for i := 0; i < 3; i++ {
			err := g.r.routeGuardHop(s, 28, 27)
			if i == 0 {
				first = err
			}
			if (err != nil) != (want != "") {
				t.Fatalf("class %d: hop result %v, hopGuardWhy %q", class, err, want)
			}
		}
		_ = first
		if n := lines(buf, "road: entry area=28"); n != 1 {
			t.Fatalf("class %d: entry lines %d: %s", class, n, buf)
		}
		if !strings.Contains(buf.String(), "branch=leave(halved)") || !strings.Contains(buf.String(), "potions=4") {
			t.Fatalf("class %d: %s", class, buf)
		}
		if want != "" && !errors.Is(g.r.routeGuardHop(s, 28, 27), errAreaGated) {
			t.Fatalf("class %d: closed hop is not errAreaGated", class)
		}
	}
}

func TestRoadExitProbeLines(t *testing.T) {
	g, buf := probeRig(t)
	g.w.set(func(w *world) { w.area = 28 })
	g.r.poll()
	s := g.r.latest()
	g.r.probeRoadExit("chicken", s)
	if n := lines(buf, "road: chicken area=28"); n != 1 || !strings.Contains(buf.String(), "merc=") || !strings.Contains(buf.String(), "entry=unseen") {
		t.Fatalf("chicken line: %s", buf)
	}
	g.w.set(func(w *world) { w.area = 2 })
	g.r.poll()
	g.r.probeRoadExit("chicken", g.r.latest())
	if lines(buf, "road: chicken") != 1 {
		t.Fatalf("a chicken off the road logged: %s", buf)
	}
	no := false
	g.r.probeDeath(DeathRecord{Area: 28, AreaName: "Barracks", Killer: "Zombie", Autopsy: &Autopsy{RouteGuard: "route guard: open"}}, aliveInfo{merc: &no})
	if n := lines(buf, "road: death area=28"); n != 1 || !strings.Contains(buf.String(), "merc=dead") || !strings.Contains(buf.String(), "route guard: open") {
		t.Fatalf("death line: %s", buf)
	}
}
