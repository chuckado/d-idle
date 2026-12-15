package watch

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHostGate(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	h := HostGate("127.0.0.1:8891", ok)
	for host, want := range map[string]int{
		"127.0.0.1:8891": 200, "localhost:8891": 200, "[::1]:8891": 200,
		"evil.example:8891": 403, "127.0.0.1:9": 403, "127.0.0.1": 403, "": 403,
	} {
		r := httptest.NewRequest("GET", "/api/config", nil)
		r.Host = host
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("host %q: %d, want %d", host, w.Code, want)
		}
	}
	// a LAN listener cannot know its names: no check
	r := httptest.NewRequest("GET", "/", nil)
	r.Host = "box.lan:8891"
	w := httptest.NewRecorder()
	HostGate("0.0.0.0:8891", ok).ServeHTTP(w, r)
	if w.Code != 200 {
		t.Errorf("non-loopback listener got %d", w.Code)
	}
}

func TestTokenGateCookieIsDerived(t *testing.T) {
	const tok = "long-test-value-0123456789"
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	g := tokenGate(tok, ok)
	r := httptest.NewRequest("GET", "/api/x?t="+tok, nil)
	w := httptest.NewRecorder()
	g.ServeHTTP(w, r)
	cs := w.Result().Cookies()
	if len(cs) != 1 || cs[0].Value == tok || cs[0].Value != SessionValue(tok) {
		t.Fatalf("cookie %+v", cs)
	}
	if !cs[0].HttpOnly || cs[0].SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie flags %+v", cs[0])
	}
	r = httptest.NewRequest("GET", "/api/x", nil)
	r.AddCookie(cs[0])
	w = httptest.NewRecorder()
	g.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Errorf("derived cookie refused: %d", w.Code)
	}
	r = httptest.NewRequest("GET", "/api/x", nil)
	r.AddCookie(&http.Cookie{Name: "d2dview", Value: "other"})
	w = httptest.NewRecorder()
	g.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Errorf("wrong cookie: %d", w.Code)
	}
	// the answer routes accept the same cookie
	ar := httptest.NewRequest("POST", "/x", nil)
	ar.AddCookie(cs[0])
	if !(AnswerOptions{Token: tok}).tokenOK(ar) {
		t.Error("answer gate refuses the derived cookie")
	}
}

func TestHelloGate(t *testing.T) {
	h := HelloGate("tok", http.NotFoundHandler())
	r := httptest.NewRequest("GET", "/api/hello?n=abcdefgh12", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), HelloProof("tok", "abcdefgh12")) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/hello?n=x", nil))
	if w.Code != 400 {
		t.Errorf("short nonce: %d", w.Code)
	}
	if HelloProof("tok", "abcdefgh12") == HelloProof("tok2", "abcdefgh12") {
		t.Error("proof ignores the token")
	}
}

// A login that arrives through a cross-site hop (the file:// page of `d.idle open`, the tray item) must end with a
// cookie the redirected request may send: SameSite=Lax, 30 days, HttpOnly, and the redirect drops the token.
func TestTokenGateLoginFromCrossSiteHop(t *testing.T) {
	const tok = "long-test-value-0123456789"
	g := tokenGate(tok, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	r := httptest.NewRequest("GET", "/watch?t="+tok, nil)
	r.Header.Set("Accept", "text/html")
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	r.Header.Set("Origin", "null")
	w := httptest.NewRecorder()
	g.ServeHTTP(w, r)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/watch" {
		t.Fatalf("login: %d %q", w.Code, w.Header().Get("Location"))
	}
	c := w.Result().Cookies()[0]
	if c.SameSite != http.SameSiteLaxMode || !c.HttpOnly || c.MaxAge != int(tokenCookieAge/time.Second) {
		t.Errorf("cookie %+v", c)
	}
	// no token, no cookie: still the sign-in page
	r = httptest.NewRequest("GET", "/watch", nil)
	r.Header.Set("Accept", "text/html")
	w = httptest.NewRecorder()
	g.ServeHTTP(w, r)
	if w.Code != 401 || !strings.Contains(w.Body.String(), "needs its token") {
		t.Errorf("no credentials: %d", w.Code)
	}
}
