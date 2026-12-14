package watch

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net"
	"net/http"
	"strings"
)

// HostGate refuses a request whose Host header is not the loopback address the listener is bound to (DNS rebinding: a
// page on another name that resolves to 127.0.0.1 must not reach the API with the browser's cookie). It does nothing
// when addr is not a loopback address with a fixed port, because a LAN or tailscale listener is reached by names we
// cannot know.
func HostGate(addr string, next http.Handler) http.Handler {
	_, port, err := net.SplitHostPort(addr)
	if err != nil || port == "" || port == "0" || !Loopback(addr) {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hh, hp, err := net.SplitHostPort(r.Host)
		if err != nil || hp != port || !isLoopbackName(hh) {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isLoopbackName(h string) bool {
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// SessionValue is what the d2dview cookie holds: a value derived from the token, so the cookie jar never has the
// token itself (which is also a bearer for every write route).
func SessionValue(token string) string {
	m := hmac.New(sha256.New, []byte(token))
	m.Write([]byte("d2dview-session-v1"))
	return hex.EncodeToString(m.Sum(nil))
}

// CookieOK reports whether a d2dview cookie value is the session value of token (a cookie set before this change
// held the token itself and is still accepted).
func CookieOK(v, token string) bool {
	if token == "" || v == "" {
		return false
	}
	a := subtle.ConstantTimeCompare([]byte(v), []byte(SessionValue(token)))
	b := subtle.ConstantTimeCompare([]byte(v), []byte(token))
	return a|b == 1
}

// HelloRoute lets a client check who answers before it sends the token: GET /api/hello?n=<nonce> returns
// HMAC-SHA256(token, "hello:"+nonce) in hex. Only a server that knows the token can produce it. It needs no
// credentials and exposes nothing but the proof.
const HelloRoute = "/api/hello"

// HelloProof is the proof for nonce.
func HelloProof(token, nonce string) string {
	m := hmac.New(sha256.New, []byte(token))
	m.Write([]byte("hello:" + nonce))
	return hex.EncodeToString(m.Sum(nil))
}

// HelloGate answers HelloRoute and passes everything else to next. With no token it is a no-op (no secret to protect).
func HelloGate(token string, next http.Handler) http.Handler {
	if token == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != HelloRoute || r.Method != http.MethodGet {
			next.ServeHTTP(w, r)
			return
		}
		n := r.URL.Query().Get("n")
		if len(n) < 8 || len(n) > 128 || strings.ContainsAny(n, " \r\n") {
			http.Error(w, "bad nonce", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Write([]byte(`{"hello":"didle","proof":"` + HelloProof(token, n) + `"}` + "\n"))
	})
}
