// Command h264serve is the prototype server of card h264proto: it serves one H.264 stream (fragmented MP4 or MPEG-TS) over
// HTTP from an ffmpeg encoder, for the player prototype in experiments/h264proto and for measurements. Not wired into the
// bot (docs/research/h264-prototype-2026-12-13.md); default off by being a separate program.
//
//	h264serve -addr 127.0.0.1:18950 -source test            # lavfi pattern with a burned-in clock
//	h264serve -source display -display :105                 # an instance's private X display
//	h264serve -source tap -tap http://127.0.0.1:8893        # the d2dview tap (JPEG frames piped into the encoder)
//
// The token is read from the file given by -token-file (never from argv) and checked as "Authorization: Bearer".
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"

	"d2lod-bot/internal/watch"
	"d2lod-bot/internal/watch/h264"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:18950", "listen address (loopback by default)")
	source := flag.String("source", "test", "test | display | tap")
	display := flag.String("display", "", "X display for -source display")
	tap := flag.String("tap", "", "d2dview base URL for -source tap")
	tokenFile := flag.String("token-file", "", "file holding the bearer token (empty: no auth, loopback only)")
	fmtName := flag.String("format", "fmp4", "fmp4 | ts")
	enc := flag.String("encoder", "", "libx264 | vaapi | videotoolbox (default auto)")
	fps := flag.Int("fps", 25, "frames per second (the game's native rate; keep >= 25)")
	size := flag.String("size", "586x440", "test pattern size")
	waitKey := flag.Bool("waitkey", false, "a joining viewer starts at the next keyframe instead of the current GOP (no lag, up to keyint frames startup)")
	keyint := flag.Int("keyint", 0, "keyframe interval in frames (default: fps)")
	flag.Parse()

	o := h264.Options{FPS: *fps, Format: h264.Format(*fmtName), Encoder: h264.Encoder(*enc), Keyint: *keyint}
	c := h264.Config{}
	switch *source {
	case "test":
		// a moving pattern plus the wall clock burned in (seconds.centiseconds of the UTC minute): setpts=RTCTIME makes the pts
		// the epoch time so drawtext can print it, the last setpts restores a clean 25 fps timeline for the encoder. A screenshot
		// of the player next to the player host's clock gives the generation-to-display latency (both hosts NTP-synced; offset
		// measured with a persistent ssh connection, docs/research/h264-prototype-2026-12-13.md).
		vf := fmt.Sprintf("setpts=RTCTIME/(TB*1000000),drawtext=text='%%{pts\\:gmtime\\:0\\:%%S}.%%{eif\\:mod(t*100\\,100)\\:d\\:2}':fontsize=56:x=300:y=380:fontcolor=white:box=1:boxcolor=black,setpts=N/(%d*TB)", *fps)
		o.Input = []string{"-re", "-f", "lavfi", "-i", fmt.Sprintf("testsrc2=size=%s:rate=%d,%s", *size, *fps, vf)}
	case "display":
		o.Display = *display
	case "tap":
		fs, err := watch.TapCapture(watch.TapOptions{URL: *tap, FPS: *fps})
		if err != nil {
			log.Fatal(err)
		}
		o.FromFrames, c.Frames = true, h264.FrameSource(fs)
	default:
		log.Fatalf("unknown -source %q", *source)
	}
	if *tokenFile != "" {
		b, err := os.ReadFile(*tokenFile)
		if err != nil {
			log.Fatal(err)
		}
		c.Token = strings.TrimSpace(string(b))
	}
	c.Options, c.WaitKey = o, *waitKey
	r, err := h264.New(c)
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/stream.h264", r.Handler())
	srv := &http.Server{Addr: *addr, Handler: mux}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() { <-ctx.Done(); srv.Close() }()
	log.Printf("h264serve on http://%s/stream.h264 (%s, %s)", *addr, *source, *fmtName)
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
