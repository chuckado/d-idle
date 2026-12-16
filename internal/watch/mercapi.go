package watch

import (
	"errors"
	"net/http"
	"sync"

	"d2lod-bot/internal/merc"
)

// The mercenary routes (docs/merc-revive.md): GET /api/merc (state, price, gold, the Revive mercenary button and the
// open request, schema watch.merc/1) on the viewer, POST /api/merc/revive and /api/merc/cancel on the answer listener
// with the same gates as the repair and inventory POSTs. The desk is late-bound, 503 off until then.

var (
	MercRoutes     = []string{"/api/merc"}
	MercPostRoutes = []string{"/api/merc/revive", "/api/merc/cancel", "/api/merc/claim"}
)

// MercDesk is what the routes need from the bot side (merc.PlayerRevive through mercAPIAdapter in cmd/d2bot).
type MercDesk interface {
	View() any
	Request() (any, error)
	Cancel() error
}

// MercClaimDesk is the optional part of the desk behind POST /api/merc/claim (the player's order to take the free Rogue,
// card mercplayer): a desk without it answers 404.
type MercClaimDesk interface {
	Claim() (any, error)
}

// MercAPI holds the desk once it exists.
type MercAPI struct {
	mu sync.Mutex
	d  MercDesk
}

func NewMercAPI() *MercAPI { return &MercAPI{} }

func (a *MercAPI) Bind(d MercDesk) { a.mu.Lock(); a.d = d; a.mu.Unlock() }

func (a *MercAPI) desk() MercDesk { a.mu.Lock(); defer a.mu.Unlock(); return a.d }

// Handler serves the viewer GET route.
func (a *MercAPI) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("/api/merc", func(w http.ResponseWriter, r *http.Request) {
		d := a.desk()
		if d == nil {
			writeJSON(w, http.StatusServiceUnavailable, policyReply{Code: "off", Error: "the mercenary is not available yet"})
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, 200, mercWire(d.View()))
	})
	return readOnly(m)
}

// mercViewWire is merc.PlayerView plus the Go-only fields it keeps off its own json (card mercfieldsapi). Additive: the
// embedded fields keep their place and these four are appended; each is omitted when not read, and all are when State is
// none. LifePct is a pointer so a dead merc's 0 is sent and an unread one is absent.
type mercViewWire struct {
	merc.PlayerView
	Name    string `json:"name,omitempty"`
	Level   int    `json:"level,omitempty"`
	LifePct *int   `json:"lifePct,omitempty"`
	Kind    string `json:"kind,omitempty"`
}

// mercWire lifts the fields; any other desk reply (a test desk, a future type) goes out unchanged.
func mercWire(v any) any {
	var pv merc.PlayerView
	switch x := v.(type) {
	case merc.PlayerView:
		pv = x
	case *merc.PlayerView:
		if x == nil {
			return v
		}
		pv = *x
	default:
		return v
	}
	return mercViewWire{PlayerView: pv, Name: pv.Name, Level: pv.Level, LifePct: pv.LifePct, Kind: pv.Kind}
}

// PostHandler serves the two POST routes.
func (a *MercAPI) PostHandler(o AnswerOptions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b struct{}
		if !policyGate(o, w, r, &b) {
			return
		}
		d := a.desk()
		if d == nil {
			writeJSON(w, http.StatusServiceUnavailable, policyReply{Code: "off", Error: "the mercenary is not available yet"})
			return
		}
		var (
			err error
			res any
		)
		switch r.URL.Path {
		case "/api/merc/revive":
			res, err = d.Request()
		case "/api/merc/cancel":
			err = d.Cancel()
		case "/api/merc/claim":
			cd, ok := d.(MercClaimDesk)
			if !ok {
				http.NotFound(w, r)
				return
			}
			res, err = cd.Claim()
		default:
			http.NotFound(w, r)
			return
		}
		var ref invRefusal
		switch {
		case err == nil:
			writeJSON(w, 200, map[string]any{"ok": true, "request": res})
		case errors.As(err, &ref):
			writeJSON(w, http.StatusConflict, policyReply{Code: ref.Kind(), Error: ref.Error()})
		default:
			writeJSON(w, http.StatusInternalServerError, policyReply{Code: "internal", Error: "could not save the request"})
		}
	})
}
