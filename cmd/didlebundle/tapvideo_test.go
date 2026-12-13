package main

import "testing"

// Card viewerfps2: the app's tap asks for the viewerfps1 frame rate and the framefeed ring; without them d2dview runs at
// its default 6 fps on the screenshot verb (the owner's 6 fps report, 2026-12-05).
func TestTapAsksForVideoRateAndRing(t *testing.T) {
	c := 1
	p, err := BuildPlan(testInput(false, &c))
	if err != nil {
		t.Fatal(err)
	}
	f := planFlags(p.Tap.Args)
	if f["-fps"] != TapFPS || TapFPS != "25" {
		t.Errorf("-fps = %q, want 25", f["-fps"])
	}
	if f["-frame-backoff"] != TapBackoff {
		t.Errorf("-frame-backoff = %q", f["-frame-backoff"])
	}
	if f["-feed"] != "auto" {
		t.Errorf("-feed = %q, want auto", f["-feed"])
	}
	if _, ok := f["-jpeg"]; !ok {
		t.Error("-jpeg dropped: the screenshot fallback would send PNG")
	}
}
