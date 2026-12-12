package d2dinput

import "strings"

// ScrubCrashEnv drops every SENTRY_* variable and D2D_CRASH_NOTES from env. d2d starts crash reporting (minidumps, frames
// to a third party) only with --send-crash-reports AND a SENTRY_DSN; the bundle never passes the flag, and this makes sure
// a DSN exported in the player's shell cannot reach the engine either (docs/research/phone-home-audit-2026-12-10.md).
// Names compare case-insensitively (Windows environments are).
func ScrubCrashEnv(env []string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		name = strings.ToUpper(name)
		if strings.HasPrefix(name, "SENTRY_") || name == "D2D_CRASH_NOTES" {
			continue
		}
		out = append(out, kv)
	}
	return out
}
