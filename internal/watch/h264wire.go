package watch

import "net/http"

// H264Route is the H.264 live stream of contract 1.7 (docs/contracts/watch-api/vq.md). It is mounted by Serve behind the
// viewer gate; MJPEG (/stream) stays beside it.
const H264Route = "/stream.h264"

// H264 is the encoder side of the route, implemented by internal/watch/h264.Relay. The watch package does not import it:
// the host (d2bot) builds one when ffmpeg and an encoder are found and passes it in ServeOptions.
type H264 interface {
	Handler() http.Handler
	Info() (encoder string, fps, keyint int)
	Close()
}

// VideoCaps is the "video" block of GET /api/config (contract 1.7). Absent when H.264 is not served.
type VideoCaps struct {
	H264      bool   `json:"h264"`
	Encoder   string `json:"encoder"`
	Container string `json:"container"`
	URL       string `json:"url"`
	FPS       int    `json:"fps"`
	Keyint    int    `json:"keyint"`
}

// SetH264 advertises the H.264 route in /api/config. Call before serving (Serve does).
func (h *Hub) SetH264(s H264) {
	if s == nil {
		h.h264 = nil
		return
	}
	enc, fps, key := s.Info()
	h.h264 = &VideoCaps{H264: true, Encoder: enc, Container: "fmp4", URL: H264Route, FPS: fps, Keyint: key}
}

// h264Handler answers the route: the relay when there is one, else plain words (contract 1.7).
func h264Handler(s H264) http.Handler {
	if s != nil {
		return s.Handler()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "h264 video is not enabled on this bot", http.StatusNotFound)
	})
}
