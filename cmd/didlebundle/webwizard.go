package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Browser first-run setup (UX review 2026-12-03, I9). The launcher serves one small page on 127.0.0.1 (a port of its
// own; d2bot, which serves the dashboard, is not running yet on a first run). The page asks the same questions as the
// terminal wizard through the same Wizard helpers and the same Settings file, then follows the launcher to the dashboard.
// It never writes the game folder and makes no outbound request. Access stays at its current value (loopback on a first
// run); the phone/LAN/Tailscale choice is a collapsed section with its warning (I11).

//go:embed webwizard.html
var webWizardHTML []byte

// WebSetup is the running setup page.
type WebSetup struct {
	w    *Wizard
	save func(Settings) error
	ln   net.Listener
	srv  *http.Server

	mu    sync.Mutex
	cur   Settings
	done  bool          // a hero was saved; the form is closed
	ready string        // dashboard base address, set once the launcher has planned the start
	token func() string // the dashboard access token (empty until d2bot wrote it); only /api/state hands it to the page
	out   chan Settings
}

// StartWebSetup listens on a free loopback port and serves the page until Close.
func StartWebSetup(listen func(network, addr string) (net.Listener, error), w *Wizard, cur Settings, save func(Settings) error) (*WebSetup, error) {
	ln, err := listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("cannot open the setup page: %v (run didle --terminal to answer in this window)", err)
	}
	s := &WebSetup{w: w, save: save, ln: ln, cur: cur, out: make(chan Settings, 1)}
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.page)
	mux.HandleFunc("/api/state", s.guard(s.state))
	mux.HandleFunc("/api/check", s.guard(s.check))
	mux.HandleFunc("/api/save", s.guard(s.submit))
	s.srv = &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = s.srv.Serve(ln) }()
	return s, nil
}

func (s *WebSetup) URL() string { return "http://" + s.ln.Addr().String() + "/" }

// Wait blocks until the page saved the settings (or ctx ends).
func (s *WebSetup) Wait(ctx context.Context) (Settings, error) {
	select {
	case set := <-s.out:
		return set, nil
	case <-ctx.Done():
		return Settings{}, errors.New("setup was interrupted; nothing was saved")
	}
}

// Ready tells the page where the dashboard is, so the same tab can move on to it.
// token reads the access token (nil: none). The page is sent to the signed-in link only once the token is known, so the
// dashboard never greets the player with "needs its token again". The token travels only in the state reply to the
// loopback page (Host and Origin guarded) and is never logged.
func (s *WebSetup) Ready(dashboard string, token func() string) {
	s.mu.Lock()
	s.ready, s.token = dashboard, token
	s.mu.Unlock()
}

func (s *WebSetup) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = s.srv.Shutdown(ctx)
}

// guard keeps other web pages from driving the setup: the Host must be this server's own address (DNS rebinding), and
// a request that carries an Origin must come from it (cross-site posts).
func (s *WebSetup) guard(h http.HandlerFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		_, port, _ := net.SplitHostPort(s.ln.Addr().String())
		okHost := r.Host == "127.0.0.1:"+port || r.Host == "localhost:"+port
		if o := r.Header.Get("Origin"); okHost && o != "" && o != "http://"+r.Host {
			okHost = false
		}
		if !okHost {
			http.Error(rw, "not allowed", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodPost && !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			http.Error(rw, "json only", http.StatusUnsupportedMediaType)
			return
		}
		h(rw, r)
	}
}

func (s *WebSetup) page(rw http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(rw, r)
		return
	}
	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	rw.Header().Set("Cache-Control", "no-store")
	rw.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self' http://127.0.0.1:* http://localhost:*; img-src data:")
	_, _ = rw.Write(webWizardHTML)
}

func writeJSON(rw http.ResponseWriter, code int, v any) {
	rw.Header().Set("Content-Type", "application/json")
	rw.Header().Set("Cache-Control", "no-store")
	rw.WriteHeader(code)
	_ = json.NewEncoder(rw).Encode(v)
}

type gameView struct {
	Dir     string `json:"dir"`
	OK      bool   `json:"ok"`
	Zip     bool   `json:"zip,omitempty"`
	Summary string `json:"summary"`
	Message string `json:"message"` // the plain sentence for a folder that cannot be used
}

// plainGame turns a report into what the page shows: the common failure (the folder is not classic Diablo II) gets one
// plain sentence, then the specific fix.
func plainGame(dir string, r GameReport) gameView {
	v := gameView{Dir: dir, OK: r.Launchable(false), Summary: r.Summary}
	if v.OK {
		return v
	}
	switch r.Verdict {
	case VerdictNoFolder, VerdictResurrected:
		v.Message = "This folder does not hold classic Diablo II (the 2001 game with Lord of Destruction, version 1.14d; Diablo II: Resurrected does not work). Choose the folder you installed the classic game into. " + r.Fix
	default:
		v.Message = r.Fix
	}
	return v
}

type setupState struct {
	Classes []Class    `json:"classes"`
	Default string     `json:"default_class"`
	Found   []gameView `json:"found"`
	Game    string     `json:"game"`
	Name    string     `json:"name"`
	Class   string     `json:"class"`
	Access  string     `json:"access"`
	Done    bool       `json:"done"`
	Ready   string     `json:"ready"`
}

func (s *WebSetup) state(rw http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	cur, done, ready, tok := s.cur, s.done, s.ready, s.token
	s.mu.Unlock()
	if ready != "" && tok != nil {
		if t := strings.TrimSpace(tok()); t != "" {
			ready = DashboardURL(ready, t)
		} else {
			ready = "" // not signed in yet: the page keeps polling
		}
	}
	st := setupState{Classes: s.w.Classes, Default: s.w.DefaultCls, Game: cur.Game, Name: cur.Name,
		Access: firstNonEmpty(cur.Access, AccessLoopback), Done: done, Ready: ready, Found: []gameView{}}
	st.Class = s.w.DefaultCls
	if cur.Class != nil {
		for _, c := range s.w.Classes {
			if c.D2DIndex == *cur.Class {
				st.Class = c.ID
			}
		}
	}
	if !done {
		for _, f := range s.w.detect() {
			st.Found = append(st.Found, plainGame(f.dir, f.rep))
		}
	}
	writeJSON(rw, http.StatusOK, st)
}

func readJSON(rw http.ResponseWriter, r *http.Request, v any) bool {
	if r.Method != http.MethodPost {
		http.Error(rw, "post only", http.StatusMethodNotAllowed)
		return false
	}
	if err := json.NewDecoder(http.MaxBytesReader(rw, r.Body, 1<<16)).Decode(v); err != nil {
		writeJSON(rw, http.StatusBadRequest, map[string]string{"error": "That request could not be read."})
		return false
	}
	return true
}

// resolveGame checks what the player typed or picked. A zip is unpacked only when unpack is true (on save, not on check).
func (s *WebSetup) resolveGame(in string, unpack bool) (gameView, error) {
	typed := strings.Trim(strings.TrimSpace(in), `"'`)
	if typed == "" {
		return gameView{}, errors.New("Choose a game folder from the list, or type its path.")
	}
	dir := s.w.expandHome(typed)
	if !s.w.IsDir(dir) && s.w.IsFile(dir) && strings.EqualFold(filepath.Ext(dir), ".zip") {
		if !unpack {
			return gameView{Dir: dir, OK: true, Zip: true, Summary: "A zip file; it will be unpacked into this program's data folder (the zip itself is not changed)."}, nil
		}
		into, err := s.w.unpack(dir)
		if err != nil {
			return gameView{}, err
		}
		dir = into
	}
	if !s.w.IsDir(dir) {
		return gameView{}, fmt.Errorf("%s is not a folder or a .zip file on this computer.", typed)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return gameView{}, err
	}
	return plainGame(abs, s.w.report(abs)), nil
}

func (s *WebSetup) check(rw http.ResponseWriter, r *http.Request) {
	var in struct{ Dir string }
	if !readJSON(rw, r, &in) {
		return
	}
	v, err := s.resolveGame(in.Dir, false)
	if err != nil {
		writeJSON(rw, http.StatusOK, gameView{Message: err.Error()})
		return
	}
	writeJSON(rw, http.StatusOK, v)
}

func (s *WebSetup) submit(rw http.ResponseWriter, r *http.Request) {
	var in struct{ Game, Name, Class, Access string }
	if !readJSON(rw, r, &in) {
		return
	}
	fail := func(code int, msg string) { writeJSON(rw, code, map[string]string{"error": msg}) }
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.done {
		fail(http.StatusConflict, "Setup is already finished.")
		return
	}
	set := s.cur
	g, err := s.resolveGame(in.Game, true)
	if err != nil {
		fail(http.StatusBadRequest, err.Error())
		return
	}
	if !g.OK {
		fail(http.StatusBadRequest, g.Message)
		return
	}
	set.Game = g.Dir
	if err := ValidName(in.Name); err != nil {
		fail(http.StatusBadRequest, err.Error())
		return
	}
	set.Name = in.Name
	if !HasSave(os.DirFS(s.w.Data), set.Name) {
		var cls *Class
		for i, c := range s.w.Classes {
			if c.ID == in.Class {
				cls = &s.w.Classes[i]
			}
		}
		if cls == nil {
			fail(http.StatusBadRequest, "Choose a class for your hero.")
			return
		}
		set.Class = &cls.D2DIndex
	}
	switch in.Access {
	case "", AccessLoopback, AccessLAN, AccessTailscale:
		if in.Access != "" {
			set.Access = in.Access
		}
	default:
		fail(http.StatusBadRequest, "That access choice is not known.")
		return
	}
	if err := s.save(set); err != nil {
		fail(http.StatusInternalServerError, "The settings could not be saved: "+err.Error())
		return
	}
	s.cur, s.done = set, true
	s.out <- set
	writeJSON(rw, http.StatusOK, map[string]bool{"ok": true})
}
