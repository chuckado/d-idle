package h264

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func box(typ string, body ...[]byte) []byte {
	n := 8
	for _, b := range body {
		n += len(b)
	}
	out := binary.BigEndian.AppendUint32(nil, uint32(n))
	out = append(out, typ...)
	for _, b := range body {
		out = append(out, b...)
	}
	return out
}

// moofFor builds a moof whose trun carries first_sample_flags (flags 0x4): sync sample or not.
func moofFor(key bool) []byte {
	fl := uint32(0x10000)
	if key {
		fl = 0x2000000
	}
	trun := binary.BigEndian.AppendUint32(nil, 0x4)
	trun = binary.BigEndian.AppendUint32(trun, 1) // sample count
	trun = binary.BigEndian.AppendUint32(trun, fl)
	tfhd := binary.BigEndian.AppendUint32(nil, 0x20000)
	tfhd = binary.BigEndian.AppendUint32(tfhd, 1) // track id
	return box("moof", box("traf", box("tfhd", tfhd), box("trun", trun)))
}

// TestHelperFFmpeg is the fake ffmpeg: it prints init + 12 fragments (a keyframe every 5th), then waits for stdin to
// close or be killed, so the relay sees a live encoder.
func TestHelperFFmpeg(t *testing.T) {
	if os.Getenv("H264_FAKE") == "" {
		t.Skip("helper")
	}
	os.Stdout.Write(box("ftyp", []byte("isom")))
	os.Stdout.Write(box("moov", []byte("moov-data")))
	n, pace := 12, time.Duration(0)
	if os.Getenv("H264_FAKE") == "paced" {
		n, pace = 60, 30*time.Millisecond
	}
	for i := 0; i < n; i++ {
		os.Stdout.Write(moofFor(i%5 == 0))
		os.Stdout.Write(box("mdat", []byte{byte(i)}))
		time.Sleep(pace)
	}
	time.Sleep(10 * time.Second)
}

func fakeCmd(ctx context.Context, _ string, arg ...string) *exec.Cmd {
	c := exec.CommandContext(ctx, os.Args[0], "-test.run=TestHelperFFmpeg")
	c.Env = append(os.Environ(), "H264_FAKE=1")
	return c
}

func pacedCmd(ctx context.Context, _ string, arg ...string) *exec.Cmd {
	c := exec.CommandContext(ctx, os.Args[0], "-test.run=TestHelperFFmpeg")
	c.Env = append(os.Environ(), "H264_FAKE=paced")
	return c
}

func newRelay(t *testing.T, token string) *Relay {
	r, err := New(Config{Options: Options{Input: []string{"-i", "x"}, Encoder: X264}, Token: token, Command: fakeCmd, Linger: 50 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestStreamsInitAndFragments(t *testing.T) {
	r := newRelay(t, "")
	srv := httptest.NewServer(r.Handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); ct != "video/mp4" {
		t.Fatalf("content type %q", ct)
	}
	var types []string
	var keys int
	readBoxes(resp.Body, 1<<20, func(typ string, b []byte) bool {
		types = append(types, typ)
		if typ == "moof" && isKeyFragment(b) {
			keys++
		}
		return len(types) < 2+24
	})
	if strings.Join(types[:4], ",") != "ftyp,moov,moof,mdat" {
		t.Fatalf("order %v", types)
	}
	if keys != 3 { // fragments 0, 5, 10
		t.Fatalf("keyframes %d, want 3", keys)
	}
	if r.Starts() != 1 {
		t.Fatalf("starts %d", r.Starts())
	}
}

func TestLateJoinerGetsInitAndGOP(t *testing.T) {
	r := newRelay(t, "")
	srv := httptest.NewServer(r.Handler())
	defer srv.Close()
	first, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Body.Close()
	time.Sleep(300 * time.Millisecond) // all 12 fragments are out
	late, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer late.Body.Close()
	var types []string
	var ids []byte
	readBoxes(late.Body, 1<<20, func(typ string, b []byte) bool {
		types = append(types, typ)
		if typ == "mdat" {
			ids = append(ids, b[8])
		}
		return len(types) < 2+2*2
	})
	if types[0] != "ftyp" || types[1] != "moov" {
		t.Fatalf("late joiner got %v", types)
	}
	if ids[0] != 10 || ids[1] != 11 { // the GOP that began at the last keyframe
		t.Fatalf("late joiner GOP starts at %v", ids)
	}
	if r.Starts() != 1 {
		t.Fatal("second viewer started a second encoder")
	}
}

func TestAuthAndLimit(t *testing.T) {
	r := newRelay(t, "s3cret")
	r.c.MaxViewers = 1
	srv := httptest.NewServer(r.Handler())
	defer srv.Close()
	if resp, _ := http.Get(srv.URL); resp.StatusCode != 401 {
		t.Fatalf("no token: %d", resp.StatusCode)
	}
	req, _ := http.NewRequest("GET", srv.URL+"?t=s3cret", nil)
	if resp, _ := http.DefaultClient.Do(req); resp.StatusCode != 401 {
		t.Fatalf("query token must not be accepted: %d", resp.StatusCode)
	}
	req, _ = http.NewRequest("GET", srv.URL, nil)
	req.Header.Set("Authorization", "Bearer s3cret")
	a, err := http.DefaultClient.Do(req)
	if err != nil || a.StatusCode != 200 {
		t.Fatalf("auth ok: %v %v", err, a)
	}
	defer a.Body.Close()
	b, _ := http.DefaultClient.Do(req)
	if b.StatusCode != 429 {
		t.Fatalf("second viewer: %d", b.StatusCode)
	}
}

func TestStopsAfterLinger(t *testing.T) {
	r := newRelay(t, "")
	srv := httptest.NewServer(r.Handler())
	defer srv.Close()
	resp, _ := http.Get(srv.URL)
	io.ReadFull(resp.Body, make([]byte, 16))
	resp.Body.Close()
	for i := 0; i < 100; i++ {
		r.mu.Lock()
		stopped := r.cancel == nil
		r.mu.Unlock()
		if stopped {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("encoder still running after the last viewer left")
}

func TestArgs(t *testing.T) {
	a, err := Options{Display: ":105", Encoder: X264}.Args()
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Join(a, " ")
	for _, want := range []string{"x11grab", "-framerate 25", "-tune zerolatency", "-preset ultrafast", "-g 25", "-bf 0", "frag_every_frame"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in %s", want, s)
		}
	}
	v, _ := Options{Display: ":1", FPS: 30, Format: TS, Stat: func(string) (os.FileInfo, error) { return nil, nil }}.Args()
	if s := strings.Join(v, " "); !strings.Contains(s, "h264_vaapi") || !strings.Contains(s, "mpegts") || !strings.Contains(s, "-g 30") {
		t.Errorf("vaapi/ts args: %s", s)
	}
	f, _ := Options{FromFrames: true}.Args()
	if !strings.Contains(strings.Join(f, " "), "image2pipe") {
		t.Error("frames source")
	}
	if _, err := (Options{}).Args(); err == nil {
		t.Error("no source must fail")
	}
	if _, err := New(Config{Options: Options{FromFrames: true}}); err == nil {
		t.Error("FromFrames without a source must fail")
	}
}

// TestRealFFmpeg runs the real encoder on a lavfi pattern (skipped without ffmpeg): the keyframe reader must agree with
// ffmpeg's own muxer output, at one keyframe per Keyint fragments.
func TestRealFFmpeg(t *testing.T) {
	if testing.Short() {
		t.Skip("spawns ffmpeg")
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("no ffmpeg")
	}
	r, err := New(Config{Options: Options{Input: []string{"-re", "-f", "lavfi", "-i", "testsrc2=size=586x440:rate=25"}, Encoder: X264, Keyint: 10}, Linger: 50 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(r.Handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var buf bytes.Buffer
	frag, keys := 0, 0
	readBoxes(io.TeeReader(resp.Body, &buf), 8<<20, func(typ string, b []byte) bool {
		if typ == "moof" {
			frag++
			if isKeyFragment(b) {
				keys++
			}
		}
		return frag < 30
	})
	if frag != 30 || keys != 3 {
		t.Fatalf("fragments %d keyframes %d, want 30 and 3", frag, keys)
	}
}

func TestWaitKeyStartsAtKeyframe(t *testing.T) {
	r := newRelay(t, "")
	r.c.WaitKey = true
	r.c.Command = pacedCmd
	srv := httptest.NewServer(r.Handler())
	defer srv.Close()
	first, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Body.Close()
	time.Sleep(400 * time.Millisecond) // about fragment 13 is out; the next keyframe is 15
	late, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer late.Body.Close()
	var types []string
	var firstFrag []byte
	readBoxes(late.Body, 1<<20, func(typ string, b []byte) bool {
		types = append(types, typ)
		if typ == "moof" {
			firstFrag = b
		}
		return len(types) < 3
	})
	if len(types) != 3 || types[0] != "ftyp" || types[1] != "moov" || types[2] != "moof" {
		t.Fatalf("late joiner with WaitKey got %v", types)
	}
	if !isKeyFragment(firstFrag) {
		t.Fatal("first fragment of a WaitKey viewer is not a keyframe")
	}
}
