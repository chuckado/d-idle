package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

type webRig struct {
	ws    *WebSetup
	data  string
	saved atomic.Pointer[Settings]
}

func newWeb(t *testing.T, cur Settings, cands ...string) *webRig {
	t.Helper()
	r := newWiz(t, "", cands...)
	web := &webRig{data: r.data}
	ws, err := StartWebSetup(net.Listen, r.w, cur, func(s Settings) error { web.saved.Store(&s); return nil })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(ws.Close)
	web.ws = ws
	return web
}

func (r *webRig) do(t *testing.T, method, path, body string, hdr map[string]string) (int, []byte) {
	t.Helper()
	req, _ := http.NewRequest(method, strings.TrimSuffix(r.ws.URL(), "/")+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range hdr {
		if k == "Host" {
			req.Host = v
		} else {
			req.Header.Set(k, v)
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var b bytes.Buffer
	b.ReadFrom(resp.Body)
	return resp.StatusCode, b.Bytes()
}

func TestWebSetupListensOnLoopbackAndServesPage(t *testing.T) {
	r := newWeb(t, Settings{})
	if !strings.HasPrefix(r.ws.URL(), "http://127.0.0.1:") {
		t.Fatalf("url %s", r.ws.URL())
	}
	code, b := r.do(t, "GET", "/", "", nil)
	if code != 200 || !strings.Contains(string(b), "Set up d.idle") {
		t.Errorf("page %d", code)
	}
	if strings.Contains(string(b), "http://") || strings.Contains(string(b), "https://") {
		t.Error("the page must not name an outside address")
	}
}

func TestWebSetupRejectsForeignHostAndOrigin(t *testing.T) {
	r := newWeb(t, Settings{})
	for name, h := range map[string]map[string]string{
		"host":   {"Host": "evil.example:80"},
		"origin": {"Origin": "http://evil.example"},
	} {
		if code, _ := r.do(t, "GET", "/api/state", "", h); code != http.StatusForbidden {
			t.Errorf("%s: %d", name, code)
		}
	}
	// a cross-site form post cannot send json
	req, _ := http.NewRequest("POST", r.ws.URL()+"api/save", strings.NewReader("name=x"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Errorf("form post %d", resp.StatusCode)
	}
}

func TestWebSetupStateListsClassNamesAndInstalls(t *testing.T) {
	good := filepath.Join(t.TempDir(), "D2")
	writeGame(t, good, "patch-114d")
	r := newWeb(t, Settings{}, good, filepath.Join(t.TempDir(), "nothing"))
	_, b := r.do(t, "GET", "/api/state", "", nil)
	var st setupState
	if err := json.Unmarshal(b, &st); err != nil {
		t.Fatal(err)
	}
	if len(st.Found) != 1 || !st.Found[0].OK || st.Found[0].Dir != good {
		t.Errorf("found %+v", st.Found)
	}
	names := map[string]bool{}
	for _, c := range st.Classes {
		names[c.Name] = true
	}
	if !names["Sorceress"] || st.Default == "" || st.Access != AccessLoopback {
		t.Errorf("state %+v", st)
	}
	if strings.Contains(string(b), "d2d_index") && !strings.Contains(string(b), "Sorceress") {
		t.Error("class names missing")
	}
}

func TestWebSetupCheckSaysItPlainly(t *testing.T) {
	empty := t.TempDir()
	r := newWeb(t, Settings{})
	_, b := r.do(t, "POST", "/api/check", `{"dir":`+quote(empty)+`}`, nil)
	var v gameView
	json.Unmarshal(b, &v)
	if v.OK || !strings.Contains(v.Message, "does not hold classic Diablo II") {
		t.Errorf("empty folder: %+v", v)
	}
	_, b = r.do(t, "POST", "/api/check", `{"dir":"/no/such/place"}`, nil)
	json.Unmarshal(b, &v)
	if v.OK || !strings.Contains(v.Message, "not a folder") {
		t.Errorf("missing: %+v", v)
	}
}

func quote(s string) string { b, _ := json.Marshal(s); return string(b) }

func TestWebSetupSaveWritesSameSettingsAsTerminal(t *testing.T) {
	good := filepath.Join(t.TempDir(), "D2")
	writeGame(t, good, "patch-114d")
	r := newWeb(t, Settings{})
	body := func(name, cls, access string) string {
		return `{"game":` + quote(good) + `,"name":"` + name + `","class":"` + cls + `","access":"` + access + `"}`
	}
	for _, bad := range []string{body("x", "sorceress", ""), body("Zapp", "nope", ""), body("Zapp", "sorceress", "world")} {
		if code, _ := r.do(t, "POST", "/api/save", bad, nil); code != http.StatusBadRequest {
			t.Errorf("%s: %d", bad, code)
		}
	}
	if r.saved.Load() != nil {
		t.Fatal("a refused form saved something")
	}
	if code, b := r.do(t, "POST", "/api/save", body("Zapp", "sorceress", ""), nil); code != 200 {
		t.Fatalf("save %d %s", code, b)
	}
	got := r.saved.Load()
	cls, err := ParseClass("sorceress") // what --class writes
	if err != nil {
		t.Fatal(err)
	}
	if got.Game != good || got.Name != "Zapp" || got.Class == nil || *got.Class != cls || got.Access != "" {
		t.Errorf("saved %+v (access must stay unset: loopback)", got)
	}
	set, err := r.ws.Wait(context.Background())
	if err != nil || set.Name != "Zapp" {
		t.Errorf("wait %+v %v", set, err)
	}
	if code, _ := r.do(t, "POST", "/api/save", body("Zapp", "sorceress", ""), nil); code != http.StatusConflict {
		t.Errorf("second save %d", code)
	}
	r.ws.Ready("http://127.0.0.1:1", nil)
	_, b := r.do(t, "GET", "/api/state", "", nil)
	var st setupState
	json.Unmarshal(b, &st)
	if !st.Done || st.Ready != "http://127.0.0.1:1" {
		t.Errorf("state after save %+v", st)
	}
}

func TestWebSetupSavedHeroNeedsNoClass(t *testing.T) {
	good := filepath.Join(t.TempDir(), "D2")
	writeGame(t, good, "patch-114d")
	r := newWeb(t, Settings{})
	os.MkdirAll(filepath.Join(r.data, "save"), 0o755)
	os.WriteFile(filepath.Join(r.data, "save", "Zapp.d2s"), []byte("x"), 0o644)
	if code, b := r.do(t, "POST", "/api/save", `{"game":`+quote(good)+`,"name":"Zapp"}`, nil); code != 200 {
		t.Fatalf("%d %s", code, b)
	}
	if got := r.saved.Load(); got.Class != nil {
		t.Errorf("class %v for a saved hero", *got.Class)
	}
}

func TestWebSetupAdvancedAccessIsKept(t *testing.T) {
	good := filepath.Join(t.TempDir(), "D2")
	writeGame(t, good, "patch-114d")
	r := newWeb(t, Settings{})
	r.do(t, "POST", "/api/save", `{"game":`+quote(good)+`,"name":"Zapp","class":"sorceress","access":"tailscale"}`, nil)
	if got := r.saved.Load(); got == nil || got.Access != AccessTailscale {
		t.Errorf("saved %+v", got)
	}
}

// The whole launcher: no settings, WebSetup on, a "browser" that answers the page; the next start asks nothing.
func TestRunFirstRunWebSetup(t *testing.T) {
	d, fr, out, errb, game := setupMachine(t)
	d.Interactive, d.WebSetup = true, true
	d.GOOS, d.Home = "linux", t.TempDir()
	d.Stdin = strings.NewReader("")
	var got atomic.Value
	d.Open = func(u string) {
		go func() {
			resp, err := http.Post(u+"api/save", "application/json", strings.NewReader(`{"game":`+quote(game)+`,"name":"Zapp","class":"sorceress"}`))
			if err != nil {
				got.Store("err " + err.Error())
				return
			}
			resp.Body.Close()
			got.Store(resp.Status)
		}()
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	go func() { done <- run(ctx, nil, d) }()
	waitFor(t, func() bool { return strings.HasSuffix(fr.events(), "start d2bot") })
	cancel()
	if rc := <-done; rc != exitOK {
		t.Fatalf("rc %d: %s\n%s", rc, errb, out)
	}
	if v, _ := got.Load().(string); v != "200 OK" {
		t.Errorf("save answer %v", v)
	}
	if !strings.Contains(out.String(), "Setup is open in your browser: http://127.0.0.1:") {
		t.Errorf("no setup address printed: %s", out)
	}
	d.Interactive, d.Stdin = false, nil
	if rc := run(context.Background(), []string{"--dry-run"}, d); rc != exitOK {
		t.Fatalf("second start rc %d: %s", rc, errb)
	}
	set, _ := LoadSettings(filepath.Join(filepath.Dir(d.Exe), "data", "didle.json"))
	if set.Game != game || set.Name != "Zapp" || set.Class == nil || *set.Class != 4 || set.Access != AccessLoopback {
		t.Errorf("remembered %+v", set)
	}
}

func TestRunTerminalFlagKeepsTheConsoleQuestions(t *testing.T) {
	d, fr, out, errb, game := setupMachine(t)
	d.Interactive, d.WebSetup = true, true
	d.GOOS, d.Home = "linux", t.TempDir()
	d.Stdin = strings.NewReader(game + "\nZapp\nsorceress\n")
	d.Open = func(string) { t.Error("the browser must not open with --terminal") }
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	go func() { done <- run(ctx, []string{"--terminal"}, d) }()
	waitFor(t, func() bool { return strings.HasSuffix(fr.events(), "start d2bot") })
	cancel()
	if rc := <-done; rc != exitOK {
		t.Fatalf("rc %d: %s\n%s", rc, errb, out)
	}
	set, _ := LoadSettings(filepath.Join(filepath.Dir(d.Exe), "data", "didle.json"))
	if set.Game != game || set.Name != "Zapp" || set.Class == nil || *set.Class != 4 {
		t.Errorf("remembered %+v", set)
	}
}

func TestWebSetupPageNamesNoEngineWords(t *testing.T) {
	for _, w := range []string{"d2d", "d2bot", "index"} {
		if strings.Contains(strings.ToLower(string(webWizardHTML)), w) {
			t.Errorf("the page says %q", w)
		}
	}
}

func TestWebSetupCheckExpandsHome(t *testing.T) {
	home := t.TempDir()
	for _, rel := range []string{"Games/Diablo II", "Games/x/Program Files (x86)/Diablo II"} {
		writeGame(t, filepath.Join(home, filepath.FromSlash(rel)), "patch-114d")
	}
	r := newWeb(t, Settings{})
	r.ws.w.Home = home
	for _, typed := range []string{"~/Games/Diablo II", "~/Games/x/Program Files (x86)/Diablo II"} {
		_, b := r.do(t, "POST", "/api/check", `{"dir":`+quote(typed)+`}`, nil)
		var v gameView
		json.Unmarshal(b, &v)
		want := filepath.Join(home, filepath.FromSlash(typed[2:]))
		if !v.OK || v.Dir != want {
			t.Errorf("%s: %+v, want dir %s", typed, v, want)
		}
	}
	_, b := r.do(t, "POST", "/api/check", `{"dir":"~/nowhere"}`, nil)
	var v gameView
	json.Unmarshal(b, &v)
	if !strings.Contains(v.Message, "~/nowhere is not a folder") {
		t.Errorf("error must name what was typed: %q", v.Message)
	}
}

func TestWebSetupReadyLinkCarriesTokenNeverLogged(t *testing.T) {
	r := newWeb(t, Settings{})
	var tok atomic.Value
	tok.Store("")
	r.ws.Ready("http://127.0.0.1:9", func() string { return tok.Load().(string) })
	state := func() setupState {
		_, b := r.do(t, "GET", "/api/state", "", nil)
		var st setupState
		json.Unmarshal(b, &st)
		return st
	}
	if got := state().Ready; got != "" {
		t.Errorf("no token yet, but ready = %q", got)
	}
	const secret = "s3cr3t-token-value-0123456789abcdef"
	tok.Store(secret + "\n")
	if got, want := state().Ready, "http://127.0.0.1:9/watch?t="+secret; got != want {
		t.Errorf("ready %q, want %q", got, want)
	}
	if strings.Contains(r.ws.w.Out.(interface{ String() string }).String(), secret) {
		t.Error("token reached the wizard output")
	}
}
