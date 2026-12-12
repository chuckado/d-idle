package watch

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// A viewer that stops reading must not slow the capture or grow a queue: the handler blocks in Write, the viewer's
// channel holds one frame (latest wins) and the misses are counted. The source is driven by the test (no pacing,
// no frame count inside a wall-clock window): the pump must take every frame the source offers, and each offer
// has only a generous upper-bound timeout, so load cannot fail it; a pump that blocks on the stalled viewer does.
func TestVideoSlowViewerMissesFramesAndNothingQueues(t *testing.T) {
	const frames = 200 // 200 x 256 KiB overruns any loopback socket buffer, so the handler is blocked in Write
	src := make(chan []byte)
	v, _ := NewVideo(VideoOptions{
		Capture:      func(ctx context.Context) (<-chan []byte, error) { return src, nil },
		MaxFrame:     1 << 20,
		WriteTimeout: 30 * time.Second,
	})
	srv := httptest.NewServer(http.HandlerFunc(v.handleStream))
	// A pump stuck on the stalled viewer also deadlocks the handler's unsubscribe, so a failing run must not wait for
	// Close: it is detached, the leak only exists when the test already failed.
	defer func() { go srv.Close() }()
	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() // never read
	defer close(src)
	for n := 0; n < frames; n++ {
		f := make([]byte, 256<<10)
		f[1], f[2] = byte(n), byte(n>>8) // distinct: identical frames are skipped by the pump
		select {
		case src <- f:
		case <-time.After(10 * time.Second):
			t.Fatalf("pump took only %d of %d frames: a stalled viewer slowed the capture", n, frames)
		}
	}
	if in := v.st.in.Load(); in < frames-1 { // the last offer may not be counted yet
		t.Fatalf("pump counted %d of %d frames", in, frames)
	}
	in := v.st.in.Load()
	// Nothing queues: every viewer channel holds at most one frame.
	v.mu.Lock()
	for ch := range v.subs {
		if cap(ch) != 1 || len(ch) > 1 {
			t.Errorf("viewer channel len %d cap %d: a backlog", len(ch), cap(ch))
		}
	}
	v.mu.Unlock()
	st := v.Stats()
	if st.Missed == 0 {
		t.Fatalf("stats %+v: a stalled viewer must count missed frames", st)
	}
	// Every frame the viewer did not get was counted (slack: the sent counter may race the last frame).
	if sent := v.st.sent.Load(); st.Missed < in-sent-2 {
		t.Fatalf("in %d sent %d missed %d: frames vanished or queued", in, sent, st.Missed)
	}
}

func TestVideoFPSCapAndDuplicateSkip(t *testing.T) {
	v, _ := NewVideo(VideoOptions{Capture: pumpCapture([]byte{0xFF, 0xD8, 1, 0xFF, 0xD9}, 5*time.Millisecond, true)})
	srv := httptest.NewServer(http.HandlerFunc(v.handleStream))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "?fps=5")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	rd := bufio.NewReader(resp.Body)
	end, parts := time.Now().Add(1500*time.Millisecond), 0
	for time.Now().Before(end) {
		readPart(t, rd)
		parts++
	}
	if parts > 12 {
		t.Fatalf("%d parts in 1.5 s with fps=5 and a duplicate-only source", parts)
	}
	if v.Stats().Same == 0 {
		t.Fatal("identical frames were not skipped")
	}
}
