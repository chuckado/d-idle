package h264

import (
	"context"
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"io"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// FrameSource has the shape of watch.CaptureFunc: JPEG pictures until the channel closes. Used when Options.FromFrames is
// set (the d2dview tap path, where the game has no X display).
type FrameSource func(ctx context.Context) (<-chan []byte, error)

// Config is the relay setup. Token empty means no auth (tests only); the real server sends the same bearer check as the
// other watch routes.
type Config struct {
	Options
	Frames     FrameSource // required with FromFrames
	Token      string
	MaxViewers int           // default 3
	Linger     time.Duration // capture outlives the last viewer; default 5 s
	// Command is a seam for tests; default exec.CommandContext.
	Command func(ctx context.Context, name string, arg ...string) *exec.Cmd
	Binary  string // default "ffmpeg"
	// WaitKey: a joining viewer gets the init segment only and starts at the next keyframe (up to Keyint frames of startup
	// delay, no lag). Default false sends the current GOP at once: instant start, but a player that does not drop frames
	// stays behind live by the GOP's age (measured 290 ms extra in docs/research/h264-prototype-2026-12-13.md).
	WaitKey bool
}

// Relay is one shared encoder and its viewers. Create with New, mount Handler. Nothing runs until the first viewer.
type Relay struct {
	c Config

	mu     sync.Mutex
	subs   map[chan []byte]struct{}
	cancel context.CancelFunc
	timer  *time.Timer
	init   []byte   // fMP4 ftyp+moov
	gop    [][]byte // fMP4 fragments since the last keyframe
	starts int
	bytes  int64
}

// New validates the options (the ffmpeg arguments are built once so a bad setup fails at start, not on the first viewer).
func New(c Config) (*Relay, error) {
	if _, err := c.Options.Args(); err != nil {
		return nil, err
	}
	if c.FromFrames && c.Frames == nil {
		return nil, errors.New("h264: FromFrames needs a Frames source")
	}
	if c.MaxViewers <= 0 {
		c.MaxViewers = 3
	}
	if c.Linger <= 0 {
		c.Linger = 5 * time.Second
	}
	if c.Command == nil {
		c.Command = exec.CommandContext
	}
	if c.Binary == "" {
		c.Binary = "ffmpeg"
	}
	return &Relay{c: c, subs: map[chan []byte]struct{}{}}, nil
}

// Starts is how often an encoder was started; Viewers the joined viewers; Bytes what the encoder produced in total.
func (r *Relay) Starts() int  { r.mu.Lock(); defer r.mu.Unlock(); return r.starts }
func (r *Relay) Viewers() int { r.mu.Lock(); defer r.mu.Unlock(); return len(r.subs) }
func (r *Relay) Bytes() int64 { r.mu.Lock(); defer r.mu.Unlock(); return r.bytes }

var errFull = errors.New("h264: viewer limit reached")

func (r *Relay) join() (chan []byte, [][]byte, func(), error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.subs) >= r.c.MaxViewers {
		return nil, nil, nil, errFull
	}
	if r.timer != nil {
		r.timer.Stop()
		r.timer = nil
	}
	if r.cancel == nil {
		ctx, cancel := context.WithCancel(context.Background())
		if err := r.start(ctx); err != nil {
			cancel()
			return nil, nil, nil, err
		}
		r.cancel = cancel
	}
	ch := make(chan []byte, 64) // 2.5 s of frames; a viewer further behind is dropped (H.264 cannot skip frames)
	r.subs[ch] = struct{}{}
	var first [][]byte
	if r.init != nil {
		first = append(first, r.init)
		if !r.c.WaitKey {
			first = append(first, r.gop...)
		}
	}
	return ch, first, func() { r.leave(ch) }, nil
}

func (r *Relay) leave(ch chan []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.subs[ch]; !ok {
		return
	}
	delete(r.subs, ch)
	if len(r.subs) == 0 && r.timer == nil {
		r.timer = time.AfterFunc(r.c.Linger, r.idleStop)
	}
}

func (r *Relay) idleStop() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.subs) == 0 && r.cancel != nil {
		r.cancel()
		r.cancel, r.init, r.gop, r.timer = nil, nil, nil, nil
	}
}

// start launches ffmpeg; called with r.mu held.
func (r *Relay) start(ctx context.Context) error {
	args, _ := r.c.Options.Args()
	cmd := r.c.Command(ctx, r.c.Binary, args...)
	cmd.WaitDelay = 2 * time.Second
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	var in io.WriteCloser
	if r.c.FromFrames {
		if in, err = cmd.StdinPipe(); err != nil {
			return err
		}
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	r.starts++
	if in != nil {
		frames, err := r.c.Frames(ctx)
		if err != nil {
			cmd.Cancel()
			cmd.Wait()
			return err
		}
		go func() {
			defer in.Close()
			for {
				select {
				case f, ok := <-frames:
					if !ok {
						return
					}
					if _, err := in.Write(f); err != nil {
						return
					}
				case <-ctx.Done():
					return
				}
			}
		}()
	}
	go func() {
		defer cmd.Wait()
		r.pump(ctx, out)
		r.mu.Lock() // the encoder ended (or was stopped): viewers see EOF, the next join starts a new one
		for ch := range r.subs {
			close(ch)
			delete(r.subs, ch)
		}
		if r.cancel != nil {
			r.cancel()
		}
		r.cancel, r.init, r.gop = nil, nil, nil
		r.mu.Unlock()
	}()
	return nil
}

func (r *Relay) fan(b []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bytes += int64(len(b))
	for ch := range r.subs {
		select {
		case ch <- b:
		default:
			close(ch) // too slow: cut it; the player reconnects
			delete(r.subs, ch)
		}
	}
}

func (r *Relay) pump(ctx context.Context, out io.Reader) {
	if r.c.Format == TS {
		readChunks(out, 188*7, func(b []byte) bool { r.fan(b); return ctx.Err() == nil })
		return
	}
	var pending []byte // ftyp then moov, joined into the init segment
	var moof []byte
	readBoxes(out, 8<<20, func(typ string, box []byte) bool {
		switch typ {
		case "ftyp", "moov":
			pending = append(pending, box...)
			if typ == "moov" {
				r.mu.Lock()
				r.init = pending
				r.mu.Unlock()
				r.fan(pending)
			}
		case "moof":
			moof = box
		case "mdat":
			frag := append(append([]byte(nil), moof...), box...)
			r.mu.Lock()
			if isKeyFragment(moof) {
				r.gop = r.gop[:0]
			}
			r.gop = append(r.gop, frag)
			r.mu.Unlock()
			r.fan(frag)
		}
		return ctx.Err() == nil
	})
}

// Handler serves the stream at any path it is mounted on (the prototype mounts it at /stream.h264, ?fmt=ts is not
// needed: the format is chosen by Config). Auth is the Authorization: Bearer header, or the d2dview cookie is NOT read here.
func (r *Relay) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if r.c.Token != "" {
			got := strings.TrimPrefix(req.Header.Get("Authorization"), "Bearer ")
			if subtle.ConstantTimeCompare([]byte(got), []byte(r.c.Token)) != 1 {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
		}
		if req.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		fl, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "no streaming", http.StatusInternalServerError)
			return
		}
		ch, first, leave, err := r.join()
		if err != nil {
			code := http.StatusServiceUnavailable
			if errors.Is(err, errFull) {
				code = http.StatusTooManyRequests
			}
			http.Error(w, err.Error(), code)
			return
		}
		defer leave()
		h := w.Header()
		if r.c.Format == TS {
			h.Set("Content-Type", "video/mp2t")
		} else {
			h.Set("Content-Type", "video/mp4")
		}
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(http.StatusOK)
		fl.Flush()
		rc := http.NewResponseController(w)
		write := func(b []byte) bool {
			rc.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if _, err := w.Write(b); err != nil {
				return false
			}
			fl.Flush()
			return true
		}
		for _, b := range first {
			if !write(b) {
				return
			}
		}
		gated := r.c.WaitKey && r.c.Format != TS
		for {
			select {
			case <-req.Context().Done():
				return
			case b, ok := <-ch:
				if gated {
					if len(b) < 8 || string(b[4:8]) != "moof" || !isKeyFragment(b[:binary.BigEndian.Uint32(b[:4])]) {
						if len(b) >= 8 && string(b[4:8]) == "moof" {
							continue // not a keyframe yet
						}
					} else {
						gated = false
					}
				}
				if !ok || !write(b) {
					return
				}
			}
		}
	})
}
