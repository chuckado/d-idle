//go:build ignore

// genframes writes a synthetic, game-like 800x600 frame sequence as raw RGB (one file per scene is not needed:
// frames go to <out>/NNNN.ppm). It is NOT a recording of Diablo II: an isometric noisy ground that scrolls by whole
// pixels, a hero, wandering monsters, spell blobs and a HUD. The noise amplitude (-noise) is calibrated so that the
// mean JPEG q72 size matches the real d2d frames measured in docs/probes/video-feed-2026-11-15.md (about 70 KB).
//
//	go run genframes.go -out /tmp/vs/frames -noise 9
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand"
	"os"
	"path/filepath"
)

const W, H = 800, 600

func hash(x, y int, s uint32) uint32 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + s*2246822519
	h = (h ^ (h >> 13)) * 1274126177
	return h ^ (h >> 16)
}

var noiseAmp = 9.0

// ground colour at world pixel (wx,wy): iso diamond tiles 80x40 with a per-tile tint, a 2x2 grain, a few
// "cracks" and a river band; deliberately few distinct colours per tile like the real frames (340 to 656 per frame).
func ground(wx, wy int) (r, g, b float64) {
	u := (wx/2 + wy) / 40
	v := (wy - wx/2) / 40
	t := hash(u, v, 1)
	base := 90 + float64(t%40)
	r, g, b = base*0.8, base*0.72, base*0.5
	if (t>>8)%5 == 0 { // grass patch
		r, g, b = base*0.45, base*0.7, base*0.35
	}
	n := float64(hash(wx/2, wy/2, 7)%256)/255 - 0.5
	r += n * noiseAmp * 2.2
	g += n * noiseAmp * 2.0
	b += n * noiseAmp * 1.4
	if hash(wx/3, wy/3, 11)%97 == 0 { // pebbles
		r, g, b = r*0.5, g*0.5, b*0.5
	}
	if d := math.Abs(float64(wy) - 300 - 60*math.Sin(float64(wx)/180)); d < 26 { // river
		k := 1 - d/26
		r, g, b = r*(1-k)+30*k, g*(1-k)+70*k, b*(1-k)+110*k
	}
	return
}

type blob struct {
	x, y, rx, ry float64
	c            [3]float64
}

func render(img *image.RGBA, camX, camY int, blobs []blob, panel bool, frame int) {
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			r, g, b := ground(x+camX, y+camY)
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = clamp(r), clamp(g), clamp(b), 255
		}
	}
	for _, bl := range blobs {
		for y := int(bl.y - bl.ry); y <= int(bl.y+bl.ry); y++ {
			for x := int(bl.x - bl.rx); x <= int(bl.x+bl.rx); x++ {
				if x < 0 || y < 0 || x >= W || y >= H-100 {
					continue
				}
				dx, dy := (float64(x)-bl.x)/bl.rx, (float64(y)-bl.y)/bl.ry
				d := dx*dx + dy*dy
				if d > 1 {
					continue
				}
				sh := 1 - d*0.6 + float64(hash(x, y, 3)%16)/255
				img.Set(x, y, color.RGBA{clamp(bl.c[0] * sh), clamp(bl.c[1] * sh), clamp(bl.c[2] * sh), 255})
			}
		}
	}
	// HUD bar
	for y := H - 100; y < H; y++ {
		for x := 0; x < W; x++ {
			n := float64(hash(x/2, y/2, 5)%256) / 255
			v := 22 + n*10
			if y == H-100 || y == H-99 {
				v = 110
			}
			img.Set(x, y, color.RGBA{clamp(v), clamp(v * 0.9), clamp(v * 0.8), 255})
		}
	}
	orb := func(cx int, c [3]float64) {
		for y := H - 90; y < H-10; y++ {
			for x := cx - 40; x < cx+40; x++ {
				dx, dy := float64(x-cx), float64(y-(H-50))
				if dx*dx+dy*dy < 1600 {
					s := 0.5 + 0.5*(1-math.Hypot(dx, dy)/40)
					img.Set(x, y, color.RGBA{clamp(c[0] * s), clamp(c[1] * s), clamp(c[2] * s), 255})
				}
			}
		}
	}
	orb(60, [3]float64{200, 20, 20})
	orb(740, [3]float64{30, 50, 200})
	for k := 0; k < 10; k++ { // belt / skill slots with fake glyph noise
		for y := H - 80; y < H-20; y++ {
			for x := 180 + k*44; x < 180+k*44+38; x++ {
				v := 40 + float64(hash(x, y, uint32(k))%60)
				img.Set(x, y, color.RGBA{clamp(v), clamp(v * 0.9), clamp(v * 0.7), 255})
			}
		}
	}
	if panel { // inventory-like panel on the right: dark, a 10x4 item grid, text-like lines
		for y := 0; y < H-100; y++ {
			for x := 400; x < W; x++ {
				v := 18 + float64(hash(x/2, y/2, 9)%14)
				img.Set(x, y, color.RGBA{clamp(v), clamp(v * 0.9), clamp(v * 0.85), 255})
			}
		}
		for gy := 0; gy < 4; gy++ {
			for gx := 0; gx < 10; gx++ {
				c := hash(gx, gy, 21)
				if c%3 == 0 {
					continue
				}
				for y := 300 + gy*29; y < 300+gy*29+27; y++ {
					for x := 420 + gx*29; x < 420+gx*29+27; x++ {
						v := 60 + float64(hash(x, y, c)%90)
						img.Set(x, y, color.RGBA{clamp(v * float64(1+c%3) / 2), clamp(v), clamp(v * 0.6), 255})
					}
				}
			}
		}
		for ln := 0; ln < 14; ln++ {
			for x := 430; x < 430+int(hash(ln, 0, 4)%250); x++ {
				for y := 40 + ln*14; y < 40+ln*14+7; y++ {
					if hash(x/2, y, 6)%3 != 0 {
						img.Set(x, y, color.RGBA{200, 190, 150, 255})
					}
				}
			}
		}
	}
	_ = frame
}

func clamp(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

func main() {
	out := flag.String("out", "/tmp/vs/frames", "output dir")
	flag.Float64Var(&noiseAmp, "noise", 9, "ground noise amplitude")
	perScene := flag.Int("n", 100, "frames per scene")
	flag.Parse()
	os.MkdirAll(*out, 0o755)
	rng := rand.New(rand.NewSource(7))
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	camX, camY := 1000, 800
	type mon struct{ x, y, vx, vy float64 }
	mons := make([]mon, 6)
	for i := range mons {
		mons[i] = mon{float64(150 + rng.Intn(500)), float64(100 + rng.Intn(350)), 0, 0}
	}
	scenes := []string{"idle", "walk", "fight", "panel"}
	n := 0
	for si, sc := range scenes {
		for f := 0; f < *perScene; f++ {
			if sc == "walk" { // 3 px/frame east + 1.5 north-ish: whole pixels, like d2d's camera
				camX += 4
				camY += 2 * (f % 2)
			}
			var blobs []blob
			blobs = append(blobs, blob{400, 270, 22, 44, [3]float64{150, 120, 90}}) // hero
			for i := range mons {
				m := &mons[i]
				if sc != "idle" {
					m.vx += rng.Float64() - 0.5
					m.vy += rng.Float64() - 0.5
					m.x += m.vx * 0.6
					m.y += m.vy * 0.6
					if sc == "walk" {
						m.x -= 4
					}
					m.x = math.Min(math.Max(m.x, 30), 770)
					m.y = math.Min(math.Max(m.y, 60), 480)
				}
				blobs = append(blobs, blob{m.x, m.y, 18, 36, [3]float64{110, 60 + float64(i*15), 60}})
			}
			if sc == "fight" {
				for k := 0; k < 3; k++ { // spell blobs flying
					a := float64(f*7+k*120) * math.Pi / 180
					blobs = append(blobs, blob{400 + 150*math.Cos(a)*float64(f%30)/30, 270 + 100*math.Sin(a)*float64(f%30)/30, 14, 14, [3]float64{255, 200 + float64(k*20), 80}})
				}
			}
			render(img, camX, camY, blobs, sc == "panel", f)
			fn := filepath.Join(*out, fmt.Sprintf("%04d_%s.ppm", n, sc))
			fh, _ := os.Create(fn)
			fmt.Fprintf(fh, "P6\n%d %d\n255\n", W, H)
			row := make([]byte, W*3)
			for y := 0; y < H; y++ {
				for x := 0; x < W; x++ {
					i := img.PixOffset(x, y)
					row[x*3], row[x*3+1], row[x*3+2] = img.Pix[i], img.Pix[i+1], img.Pix[i+2]
				}
				fh.Write(row)
			}
			fh.Close()
			n++
		}
		_ = si
	}
	fmt.Println("frames:", n)
}
