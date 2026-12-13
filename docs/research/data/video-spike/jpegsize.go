//go:build ignore

// jpegsize reads the PPM frames of a directory, encodes each with Go's image/jpeg at the given qualities (what
// d2dview's tap path does) and reports mean and p95 bytes per frame per scene and per quality, plus the CPU time
// of one encode (process user+sys CPU, single goroutine, frames already in memory as *image.RGBA).
//
//	nice -n 19 go run jpegsize.go -dir /tmp/vs/frames -q 50,65,72,85
package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func readPPM(p string) *image.RGBA {
	f, _ := os.Open(p)
	defer f.Close()
	br := bufio.NewReader(f)
	var w, h, m int
	var magic string
	fmt.Fscan(br, &magic, &w, &h, &m)
	br.ReadByte()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	row := make([]byte, w*3)
	for y := 0; y < h; y++ {
		if _, err := ioReadFull(br, row); err != nil {
			panic(err)
		}
		for x := 0; x < w; x++ {
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = row[x*3], row[x*3+1], row[x*3+2], 255
		}
	}
	return img
}

func ioReadFull(r *bufio.Reader, b []byte) (int, error) {
	n := 0
	for n < len(b) {
		k, err := r.Read(b[n:])
		n += k
		if err != nil {
			return n, err
		}
	}
	return n, nil
}

func cpu() time.Duration {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func main() {
	dir := flag.String("dir", "/tmp/vs/frames", "ppm dir")
	qs := flag.String("q", "50,65,72,85", "qualities")
	dump := flag.String("dump", "", "also write the first rep of the last quality as JPEG files here (for SSIM)")
	reps := flag.Int("reps", 3, "encode repetitions per frame for the CPU figure")
	flag.Parse()
	files, _ := filepath.Glob(filepath.Join(*dir, "*.ppm"))
	sort.Strings(files)
	imgs := make([]*image.RGBA, len(files))
	scene := make([]string, len(files))
	for i, f := range files {
		imgs[i] = readPPM(f)
		scene[i] = strings.TrimSuffix(strings.SplitN(filepath.Base(f), "_", 2)[1], ".ppm")
	}
	fmt.Println("quality,scene,frames,bytes_mean,bytes_p95,cpu_ms_per_frame")
	for _, qq := range strings.Split(*qs, ",") {
		q, _ := strconv.Atoi(qq)
		by := map[string][]int{}
		var all []int
		var buf bytes.Buffer
		c0 := cpu()
		n := 0
		for r := 0; r < *reps; r++ {
			for i, im := range imgs {
				buf.Reset()
				jpeg.Encode(&buf, im, &jpeg.Options{Quality: q})
				n++
				if r == 0 && *dump != "" {
					os.MkdirAll(*dump, 0o755)
					os.WriteFile(filepath.Join(*dump, fmt.Sprintf("%04d.jpg", i)), buf.Bytes(), 0o644)
				}
				if r == 0 {
					by[scene[i]] = append(by[scene[i]], buf.Len())
					all = append(all, buf.Len())
				}
			}
		}
		ms := float64(cpu()-c0) / float64(n) / 1e6
		by["ALL"] = all
		for _, s := range []string{"idle", "walk", "fight", "panel", "ALL"} {
			v := by[s]
			if len(v) == 0 {
				continue
			}
			sort.Ints(v)
			sum := 0
			for _, x := range v {
				sum += x
			}
			cp := ""
			if s == "ALL" {
				cp = fmt.Sprintf("%.2f", ms)
			}
			fmt.Printf("%d,%s,%d,%d,%d,%s\n", q, s, len(v), sum/len(v), v[len(v)*95/100], cp)
		}
	}
}
