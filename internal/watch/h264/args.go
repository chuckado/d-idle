// Package h264 is the H.264 live video route of the watch viewer (contract 1.7 in docs/contracts/watch-api/vq.md;
// prototype and measurements: docs/research/h264-prototype-2026-12-13.md). It is additive: internal/watch's MJPEG
// /stream is untouched and stays the fallback. One shared ffmpeg
// encodes the instance picture; every viewer gets the same bytes as fragmented MP4 or MPEG-TS over a plain HTTP response.
package h264

import (
	"fmt"
	"os"
	"strconv"
)

// Format is the container of the response.
type Format string

const (
	// FMP4 is fragmented MP4, one fragment per frame (MSE style, low latency). A late joiner gets the init segment and the
	// current GOP first so it can decode at once.
	FMP4 Format = "fmp4"
	// TS is MPEG-TS. Self-synchronising: a viewer may join at any packet boundary and waits for the next keyframe.
	TS Format = "ts"
)

// Encoder selects the video encoder.
type Encoder string

const (
	Auto   Encoder = ""        // VAAPI when the render node exists, else x264
	X264   Encoder = "libx264" // software, ultrafast, zerolatency
	VAAPI  Encoder = "vaapi"   // h264_vaapi on a render node
	Videot Encoder = "videotoolbox"
)

// DefaultKeyint is the keyframe interval in frames (about 0.5 s at 25 fps): a late viewer with wait-key waits at most this long.
const DefaultKeyint = 12

// Options describe one encoder process. Exactly one source is used: Frames (JPEG pictures piped to ffmpeg's stdin, for
// the d2dview tap or any CaptureFunc), Display (ffmpeg x11grab of an instance's private display) or Input (raw ffmpeg
// input arguments, for tests and the lavfi test pattern).
type Options struct {
	Display string
	Input   []string
	// FromFrames true: the caller writes JPEG frames to the process stdin (see Relay.Frames).
	FromFrames bool

	FPS     int // default 25: the game's native rate, never lower (owner rule 2026-12-13)
	Keyint  int // default DefaultKeyint
	Format  Format
	Encoder Encoder
	CRF     int // x264 quality (lower is better); default 26
	// RenderNode is the VAAPI device; default /dev/dri/renderD128.
	RenderNode string
	// Stat is a seam for tests (os.Stat).
	Stat func(string) (os.FileInfo, error)
}

func (o *Options) defaults() {
	if o.FPS <= 0 {
		o.FPS = 25
	}
	if o.Keyint <= 0 {
		o.Keyint = DefaultKeyint
	}
	if o.Format == "" {
		o.Format = FMP4
	}
	if o.CRF <= 0 {
		o.CRF = 26
	}
	if o.RenderNode == "" {
		o.RenderNode = "/dev/dri/renderD128"
	}
	if o.Stat == nil {
		o.Stat = os.Stat
	}
	if o.Encoder == Auto {
		o.Encoder = X264
		if _, err := o.Stat(o.RenderNode); err == nil {
			o.Encoder = VAAPI
		}
	}
}

// Args builds the ffmpeg command line (U: the VAAPI and videotoolbox branches are not run by the unit tests; libx264 with
// lavfi was run on the worker host, see the doc).
func (o Options) Args() ([]string, error) {
	o.defaults()
	fps, key := strconv.Itoa(o.FPS), strconv.Itoa(o.Keyint)
	a := []string{"-hide_banner", "-loglevel", "error", "-nostdin"}
	if o.Encoder == VAAPI {
		a = append(a, "-vaapi_device", o.RenderNode)
	}
	switch {
	case o.FromFrames:
		// Wall-clock stamps: the tap's rate is not exactly ours (and a still scene may send fewer), so the fps filter below
		// resamples to a steady rate instead of playing frames at the nominal one (which would drift behind live).
		a = append(a, "-use_wallclock_as_timestamps", "1", "-f", "image2pipe", "-c:v", "mjpeg", "-i", "-")
	case o.Display != "":
		a = append(a, "-f", "x11grab", "-draw_mouse", "0", "-framerate", fps, "-i", o.Display)
	case len(o.Input) > 0:
		a = append(a, o.Input...)
	default:
		return nil, fmt.Errorf("h264: no source (set Display, Input or FromFrames)")
	}
	// even sides (yuv420p), steady rate
	pre := "fps=" + fps + ",scale=trunc(iw/2)*2:trunc(ih/2)*2,"
	switch o.Encoder {
	case X264:
		a = append(a, "-vf", pre+"format=yuv420p", "-c:v", "libx264", "-preset", "ultrafast", "-tune", "zerolatency",
			"-profile:v", "main", "-crf", strconv.Itoa(o.CRF), "-g", key, "-keyint_min", key, "-sc_threshold", "0", "-bf", "0")
	case VAAPI:
		a = append(a, "-vf", pre+"format=nv12,hwupload", "-c:v", "h264_vaapi", "-profile:v", "main", "-qp", strconv.Itoa(o.CRF-2), "-g", key, "-bf", "0")
	case Videot:
		a = append(a, "-vf", pre+"format=yuv420p", "-c:v", "h264_videotoolbox", "-realtime", "1", "-profile:v", "main", "-b:v", "1500k", "-g", key, "-bf", "0")
	default:
		return nil, fmt.Errorf("h264: unknown encoder %q", o.Encoder)
	}
	a = append(a, "-r", fps)
	switch o.Format {
	case FMP4:
		a = append(a, "-an", "-f", "mp4", "-movflags", "frag_every_frame+empty_moov+default_base_moof+omit_tfhd_offset", "-")
	case TS:
		a = append(a, "-an", "-f", "mpegts", "-flush_packets", "1", "-muxdelay", "0", "-muxpreload", "0", "-")
	default:
		return nil, fmt.Errorf("h264: unknown format %q", o.Format)
	}
	return a, nil
}
