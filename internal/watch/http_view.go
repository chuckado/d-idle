package watch

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"
)

//go:embed web
var webFS embed.FS

// Routes of the read-only side (mounted on d2dview). Every one is GET (HEAD) only. The game video routes (VideoRoutes)
// are not in this list: d2dview has its own /stream, so only the bot's own listener (Serve) mounts them.
var ViewRoutes = []string{"/watch", "/watch/", "/api/thoughts", "/api/journal", "/api/rules", "/api/uptime", "/api/orders", "/api/orders/map",
	"/api/why", WhylineRoute, "/api/config", "/api/events", "/api/currency", HeroRoute, GlanceRoute, LayoutRoute, SurvivalRoute, ExplainRoute}

// VideoRoutes are served by ViewHandler only when a Video is set (Serve mounts them for d2bot -watch-video).
var VideoRoutes = []string{"/stream", "/shot.jpg"}

// pageCSP: scripts and styles only from this origin, no inline code; the page talks to its own origin and, for the
// answer route, to another port of the same host, so connect-src allows http(s) generally.
const pageCSP = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data: blob:; connect-src 'self' http: https:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'" // blob: the video panel shows each streamed frame as an object URL

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v) // encoding/json escapes <, > and & as < etc.
}

func queryOf(r *http.Request) string {
	if r.URL.RawQuery == "" {
		return ""
	}
	return "?" + r.URL.RawQuery
}

// ViewHandler serves the screen and its GET endpoints. It refuses every method but GET and HEAD, and it never writes
// to the store: faded thoughts are recorded by the bot side (Tick), not by a read.
func (h *Hub) ViewHandler() http.Handler {
	h.addNeedsProbe()
	m := http.NewServeMux()
	sub, _ := fs.Sub(webFS, "web")
	asset := func(name, ctype string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			b, err := fs.ReadFile(sub, name)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			serveAsset(w, r, name, b, func(w http.ResponseWriter) {
				w.Header().Set("Content-Type", ctype)
				w.Header().Set("X-Content-Type-Options", "nosniff")
				w.Header().Set("Content-Security-Policy", pageCSP)
			})
		}
	}
	page := asset("watch.html", "text/html; charset=utf-8")
	m.HandleFunc("/watch", page)
	m.HandleFunc("/watch/", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/watch/":
			page(w, r)
		case "/watch/video", "/watch/game":
			// The video used to be the "Game" tab; it now sits at the top of /watch. Old links land there, token kept.
			http.Redirect(w, r, "/watch"+queryOf(r), http.StatusFound)
		case "/watch/characters": // the Characters page (docs/charselect-ui.md); the script and the texts are plain assets
			asset("characters.html", "text/html; charset=utf-8")(w, r)
		case "/watch/nav.json": // the one list of destinations, drawn by nav.js on every page
			asset("nav.json", "application/json; charset=utf-8")(w, r)
		case "/watch/onboarding.json": // the tour words (card onboardtour)
			asset("onboarding.json", "application/json; charset=utf-8")(w, r)
		case "/watch/characters.json":
			asset("characters.json", "application/json; charset=utf-8")(w, r)
		case "/watch/app.css", "/watch/tokens.css", "/watch/reset.css", "/watch/pause.css", "/watch/shell.css", "/watch/components.css", "/watch/utilities.css", "/watch/inventory.css", "/watch/characters.css", "/watch/nav.css", "/watch/reveal-fx.css", "/watch/onboarding.css":
			asset(strings.TrimPrefix(r.URL.Path, "/watch/"), "text/css; charset=utf-8")(w, r)
		case "/watch/shell.js", "/watch/resetui.js", "/watch/pauseui.js", "/watch/supportui.js", "/watch/lootrulesui.js", "/watch/overlay.js", "/watch/characters.js", "/watch/layout.js", "/watch/layoutedit.js", "/watch/mjpeg.js", "/watch/palfeed.js", "/watch/streamstats.js", "/watch/nav.js", "/watch/sheet.js", "/watch/toast.js", "/watch/settings.js", "/watch/alerts-feed.js", "/watch/notify-tab.js", "/watch/onboarding.js":
			asset(strings.TrimPrefix(r.URL.Path, "/watch/"), "text/javascript; charset=utf-8")(w, r)
		case "/watch/layouts/stream.json", "/watch/layouts/cockpit.json":
			// the two layouts left (E11a removed the other presets), for ?layout=<name> and the "..." menu
			asset(strings.TrimPrefix(r.URL.Path, "/watch/"), "application/json; charset=utf-8")(w, r)
		default:
			if !servePanels(w, r, asset) {
				http.NotFound(w, r)
			}
		}
	})
	m.Handle(WhylineRoute, h.why.Handler())
	m.HandleFunc(HeroRoute, h.heroHandler())
	m.HandleFunc(GlanceRoute, h.glanceHandler())
	m.HandleFunc(SurvivalRoute, h.survivalHandler())
	m.HandleFunc(ExplainRoute, h.explainHandler())
	m.HandleFunc(LayoutRoute, h.layoutHandler())
	m.HandleFunc("/api/thoughts", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, h.Thoughts()) })
	m.HandleFunc("/api/journal", func(w http.ResponseWriter, r *http.Request) {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit <= 0 || limit > 1000 {
			limit = 200
		}
		writeJSON(w, 200, h.Journal(limit, r.URL.Query().Get("kind")))
	})
	m.HandleFunc("/api/rules", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, h.Rules()) })
	m.HandleFunc("/api/uptime", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, h.Uptime()) })
	m.HandleFunc("/api/orders", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, h.OrdersView()) })
	m.HandleFunc("/api/orders/map", func(w http.ResponseWriter, r *http.Request) {
		act, _ := strconv.Atoi(r.URL.Query().Get("act"))
		writeJSON(w, 200, h.OrdersMap(act))
	})
	m.HandleFunc("/api/currency", func(w http.ResponseWriter, r *http.Request) {
		v := h.Currency()
		if v == nil {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, 200, v)
	})
	m.HandleFunc("/api/config", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, h.Config()) })
	m.HandleFunc("/api/why", func(w http.ResponseWriter, r *http.Request) {
		var v WhyView
		var err error
		if k := r.URL.Query().Get("key"); k != "" {
			v, err = h.Why(k)
		} else {
			v, err = h.WhyLine(r.URL.Query().Get("line"))
		}
		if err != nil {
			writeJSON(w, 404, map[string]any{"schema": whySchema, "error": err.Error()})
			return
		}
		writeJSON(w, 200, v)
	})
	m.HandleFunc("/api/events", h.events)
	video := func(serve func(*Video, http.ResponseWriter, *http.Request)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if h.video == nil {
				http.NotFound(w, r)
				return
			}
			serve(h.video, w, r)
		}
	}
	m.HandleFunc("/stream", video((*Video).handleStream))
	m.HandleFunc("/shot.jpg", video((*Video).handleShot))
	if h.pal != nil {
		if h.pal.Stream != nil {
			m.Handle(PalFeedStreamRoute, h.pal.Stream)
		}
		if h.pal.Capability != nil {
			m.Handle(PalFeedCapRoute, h.pal.Capability)
		}
	}
	return readOnly(m)
}

// readOnly refuses everything but GET and HEAD before any handler runs.
func readOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "read-only: the watch screen answers on the answer route, not here", http.StatusMethodNotAllowed)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// SSEKeepAlive is the comment-line interval that keeps proxies from closing an idle stream.
var SSEKeepAlive = 15 * time.Second

// events is the Server-Sent Events stream: one "change" event per Hub change, carrying only the sequence number. The page
// then re-reads the views it shows. A page that cannot use EventSource polls /api/uptime and compares "seq".
func (h *Hub) events(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no streaming", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	cursor, hasCursor := eventCursor(r)
	var (
		seq       uint64
		ch        <-chan struct{}
		replay    []topicRec
		gap       bool
		gapTopics []string
	)
	if hasCursor {
		seq, ch, replay, gap, gapTopics = h.resume(cursor)
	} else {
		seq, ch = h.Changed()
	}
	// Contract 1.4: a reconnect with a cursor adds "resumed" (the bumps after it follow, one change event each) or
	// "gap" (the cursor is out of the ring: one change event naming every topic follows). Without a cursor hello is as before.
	extra := ""
	switch {
	case hasCursor && gap:
		extra = ",\"gap\":true"
	case hasCursor:
		extra = ",\"resumed\":true"
	}
	fmt.Fprintf(w, "retry: 2000\nevent: hello\ndata: {\"schema\":\"watch.event/1\",\"seq\":%d%s}\n\n", seq, extra)
	for _, rec := range replay {
		fmt.Fprintf(w, "event: change\nid: %d\ndata: {\"schema\":\"watch.event/1\",\"seq\":%d,\"topics\":[%q]}\n\n", rec.seq, rec.seq, rec.topics)
	}
	if gap {
		tp, _ := json.Marshal(gapTopics)
		fmt.Fprintf(w, "event: change\nid: %d\ndata: {\"schema\":\"watch.event/1\",\"seq\":%d,\"topics\":%s}\n\n", seq, seq, tp)
	}
	fl.Flush()
	ka := time.NewTicker(SSEKeepAlive)
	defer ka.Stop()
	pr := time.NewTicker(ProbeEvery)
	defer pr.Stop()
	for {
		select {
		case <-pr.C:
			h.PollProbes() // a moved topic closes ch; the next pass writes the change event
			continue
		case <-r.Context().Done():
			return
		case <-ka.C:
			fmt.Fprint(w, ": keepalive\n\n")
		case <-ch:
			prev := seq
			seq, ch = h.Changed()
			tp, _ := json.Marshal(h.topicsSince(prev))
			fmt.Fprintf(w, "event: change\nid: %d\ndata: {\"schema\":\"watch.event/1\",\"seq\":%d,\"topics\":%s}\n\n", seq, seq, tp)
		}
		fl.Flush()
	}
}

// eventCursor reads where a reconnecting client left off: the Last-Event-ID header (what EventSource sends by itself),
// else ?since=N (for clients that cannot set headers). Anything that is not a decimal number is no cursor.
func eventCursor(r *http.Request) (uint64, bool) {
	for _, v := range []string{r.Header.Get("Last-Event-ID"), r.URL.Query().Get("since")} {
		if n, err := strconv.ParseUint(strings.TrimSpace(v), 10, 64); err == nil {
			return n, true
		}
	}
	return 0, false
}

// RunTicker fades thoughts on the Hub's clock every period until ctx ends. It belongs to the bot side (it writes).
func (h *Hub) RunTicker(ctx context.Context, period time.Duration) {
	t := time.NewTicker(period)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			h.Tick()
		}
	}
}

// addNeedsProbe makes a change of the "needs you" rows announce the glance topic: the rows of the pluggable sources
// (GlanceSources.Needs) change without a Hub bump, so a probe compares their fingerprint. It registers once per Hub.
func (h *Hub) addNeedsProbe() {
	h.pmu.Lock()
	for _, p := range h.probes {
		if p.topic == TopicGlance {
			h.pmu.Unlock()
			return
		}
	}
	h.pmu.Unlock()
	h.AddProbe(TopicGlance, h.needsVersion)
}

// needsVersion fingerprints the needs rows (id, kind, severity, text); clock fields are not part of it.
func (h *Hub) needsVersion() string {
	h.gl.mu.Lock()
	src := h.gl.src
	h.gl.mu.Unlock()
	rows := h.questionNeeds()
	if src.Needs != nil {
		rows = append(rows, src.Needs()...)
	}
	var b strings.Builder
	for _, n := range rows {
		fmt.Fprintf(&b, "%s|%s|%s|%s\n", n.ID, n.Kind, n.Sev, n.Text)
	}
	return b.String()
}
