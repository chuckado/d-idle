package main

import (
	"strings"
	"testing"

	"d2lod-bot/internal/apppreset"
)

// Phone-home guards (docs/research/phone-home-audit-2026-12-10.md): d2d reports crashes to a third party only with
// --send-crash-reports plus a SENTRY_DSN; the bundle must give it neither.
func TestBundleNeverEnablesCrashReports(t *testing.T) {
	for _, a := range []string{apppreset.D2DArgs, D2DArgs} {
		for _, bad := range []string{"--send-crash-reports", "--enable-crash-test"} {
			if strings.Contains(a, bad) {
				t.Errorf("D2DArgs %q carries %s", a, bad)
			}
		}
	}
	for _, rt := range []bool{true, false} {
		in := testInput(true, nil)
		in.Realtime = rt
		in.BaseEnv = []string{"PATH=/bin", "SENTRY_DSN=x", "SENTRY_ENVIRONMENT=dev", "D2D_CRASH_NOTES=n"}
		p, err := BuildPlan(in)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range []Cmd{p.Bot, p.Tap} {
			if strings.Contains(strings.Join(c.Args, " "), "crash") {
				t.Errorf("%s args mention crash: %v", c.Name, c.Args)
			}
			for _, kv := range c.Env {
				if strings.HasPrefix(kv, "SENTRY_") || strings.HasPrefix(kv, "D2D_CRASH_NOTES=") {
					t.Errorf("%s env carries %s", c.Name, kv)
				}
			}
		}
	}
}
