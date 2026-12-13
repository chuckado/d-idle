package main

import (
	_ "embed"
	"net/http"
)

// codexFixture is /api/codex for the native app's Hero section: a reply recorded from a real Proving Ground bot
// (2 of 37 Act 1 entries), so the Hero shot shows the codex instead of "Codex unavailable".
//
//go:embed fixture_codex.json
var codexJSON []byte

func codexFixture(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(codexJSON)
}
