package watch

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

type fakeH264 struct{ closed atomic.Bool }

func (f *fakeH264) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "video/mp4")
		w.Write([]byte("mp4"))
	})
}
func (f *fakeH264) Info() (string, int, int) { return "libx264", 25, 12 }
func (f *fakeH264) Close()                   { f.closed.Store(true) }

func h264Get(t *testing.T, ctx context.Context, url, token string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

// Contract 1.7: the route is behind the gate, /api/config advertises video.h264, and with video on but no H.264 the route
// answers 404 in plain words and /api/config has no video block.
func TestServeH264Route(t *testing.T) {
	for _, on := range []bool{false, true} {
		r := newRig(t, "sorceress")
		o := ServeOptions{ViewAddr: "127.0.0.1:0", AnswerAddr: "127.0.0.1:0", Token: "tok"}
		o.Video, _ = NewVideo(VideoOptions{Capture: (&fakeSrc{}).capture, Linger: 10 * time.Millisecond})
		f := &fakeH264{}
		if on {
			o.H264 = f
		}
		ctx, cancel := context.WithCancel(context.Background())
		sv, err := r.sim.Hub.Serve(ctx, o)
		if err != nil {
			t.Fatal(err)
		}
		base := "http://" + sv.View.String()
		if resp, _ := h264Get(t, ctx, base+H264Route, ""); resp.StatusCode != 401 {
			t.Errorf("on=%v no token: %d", on, resp.StatusCode)
		}
		resp, body := h264Get(t, ctx, base+H264Route, "tok")
		wantCode := 404
		if on {
			wantCode = 200
		}
		if resp.StatusCode != wantCode || (on && body != "mp4") || (!on && body != "h264 video is not enabled on this bot\n") {
			t.Errorf("on=%v route: %d %q", on, resp.StatusCode, body)
		}
		_, cfg := h264Get(t, ctx, base+"/api/config", "tok")
		var c ConfigView
		if err := json.Unmarshal([]byte(cfg), &c); err != nil {
			t.Fatal(err)
		}
		if on {
			if c.Video == nil || !c.Video.H264 || c.Video.Encoder != "libx264" || c.Video.URL != "/stream.h264" || c.Video.FPS != 25 || c.Video.Keyint != 12 || c.FrameURL != "/stream" {
				t.Errorf("config video %+v frame %q", c.Video, c.FrameURL)
			}
		} else if c.Video != nil {
			t.Errorf("config video without h264: %+v", c.Video)
		}
		cancel()
		if on {
			waitFor(t, "relay closed on shutdown", f.closed.Load)
		}
	}
}
