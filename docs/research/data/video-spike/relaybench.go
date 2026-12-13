//go:build ignore

// relaybench measures the relay half only: a Go net/http handler that writes multipart/x-mixed-replace parts exactly
// like cmd/d2watch/stream.go and internal/watch/video.go (header, Content-Length, body, CRLF, Flush), from a
// pre-encoded JPEG held in memory, to N loopback clients. It reports frames/s delivered and the server process CPU.
//
//	go run relaybench.go -size 69000 -fps 25 -clients 1 -secs 10      (paced)
//	go run relaybench.go -size 69000 -fps 0  -clients 1 -secs 5       (unpaced: theoretical ceiling over loopback)
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

func cpu() time.Duration {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func main() {
	size := flag.Int("size", 69000, "bytes per frame")
	fps := flag.Float64("fps", 25, "frames per second per client (0 = as fast as the client reads)")
	clients := flag.Int("clients", 1, "viewers")
	secs := flag.Int("secs", 10, "duration")
	flag.Parse()
	body := make([]byte, *size)
	for i := range body {
		body[i] = byte(i * 7)
	}
	stop := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("/s", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "multipart/x-mixed-replace; boundary=frame")
		rc := http.NewResponseController(w)
		var tick <-chan time.Time
		if *fps > 0 {
			t := time.NewTicker(time.Duration(float64(time.Second) / *fps))
			defer t.Stop()
			tick = t.C
		}
		for {
			if tick != nil {
				select {
				case <-tick:
				case <-stop:
					return
				}
			}
			select {
			case <-stop:
				return
			default:
			}
			rc.SetWriteDeadline(time.Now().Add(3 * time.Second))
			fmt.Fprintf(w, "--frame\r\nContent-Type: image/jpeg\r\nContent-Length: %d\r\n\r\n", len(body))
			w.Write(body)
			w.Write([]byte("\r\n"))
			if rc.Flush() != nil {
				return
			}
		}
	})
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	go http.Serve(ln, mux)
	var got atomic.Int64
	var wg sync.WaitGroup
	c0 := cpu()
	t0 := time.Now()
	for i := 0; i < *clients; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp, err := http.Get("http://" + ln.Addr().String() + "/s")
			if err != nil {
				return
			}
			defer resp.Body.Close()
			br := bufio.NewReaderSize(resp.Body, 1<<16)
			for {
				n := -1
				for {
					l, err := br.ReadString('\n')
					if err != nil {
						return
					}
					if strings.HasPrefix(l, "Content-Length:") {
						n, _ = strconv.Atoi(strings.TrimSpace(l[15:]))
					}
					if l == "\r\n" && n >= 0 {
						break
					}
				}
				io.CopyN(io.Discard, br, int64(n))
				got.Add(1)
			}
		}()
	}
	time.Sleep(time.Duration(*secs) * time.Second)
	el := time.Since(t0).Seconds()
	c := cpu() - c0
	close(stop)
	fmt.Printf("size=%d fps_target=%v clients=%d: %.1f frames/s per client, %.1f MB/s total, process CPU (server+in-process readers) %.1f%% of one core\n",
		*size, *fps, *clients, float64(got.Load())/el/float64(*clients), float64(got.Load())*float64(*size)/el/1e6, 100*c.Seconds()/el)
}
