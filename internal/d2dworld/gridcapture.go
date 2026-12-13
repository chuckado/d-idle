package d2dworld

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"d2lod-bot/internal/d2map"
)

// captureSeq numbers the fixture files of one process.
var captureSeq atomic.Int32

// captureGrid writes the raw `debug grid 5` reply of a level fetch to $D2BOT_GRIDCAPTURE (a directory) when that
// variable is set: FIXTURE capture (ADR 0014), read-only, no game write. The file name carries the level rect and the
// player position at the fetch; the first line is a header, the rest are the rows exactly as d2d sent them.
func captureGrid(rect d2map.Rect, pos d2map.Point, rows []string) {
	dir := os.Getenv("D2BOT_GRIDCAPTURE")
	if dir == "" || len(rows) == 0 {
		return
	}
	if os.MkdirAll(dir, 0o755) != nil {
		return
	}
	name := fmt.Sprintf("grid-%02d-rect%d_%d_%dx%d-pos%d_%d.txt", captureSeq.Add(1), rect.X, rect.Y, rect.W, rect.H, pos.X, pos.Y)
	head := fmt.Sprintf("# d2d debug grid 5; rect X=%d Y=%d W=%d H=%d; player %d,%d; %s\n", rect.X, rect.Y, rect.W, rect.H, pos.X, pos.Y, time.Now().UTC().Format(time.RFC3339))
	_ = os.WriteFile(filepath.Join(dir, name), []byte(head+strings.Join(rows, "\n")+"\n"), 0o644)
}

// capturePresets writes the preset objects of a level fetch (id, name, position) next to the grid files when
// $D2BOT_GRIDCAPTURE is set, one object per line: FIXTURE capture, read-only.
func capturePresets(lines []string) {
	dir := os.Getenv("D2BOT_GRIDCAPTURE")
	if dir == "" || len(lines) == 0 || os.MkdirAll(dir, 0o755) != nil {
		return
	}
	name := fmt.Sprintf("presets-%02d.txt", captureSeq.Add(1))
	_ = os.WriteFile(filepath.Join(dir, name), []byte(strings.Join(lines, "\n")+"\n"), 0o644)
}
