//go:build !unix

package gear

import (
	"errors"
	"os"
	"time"
)

// lockDir is a create-exclusive lock file with a bounded wait (no flock off unix). A lock older than two minutes is
// taken for a crashed extractor's and removed.
func lockDir(dir string) (func(), error) {
	p := dir + string(os.PathSeparator) + "extract.lock"
	for i := 0; i < 4800; i++ {
		f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			f.Close()
			return func() { os.Remove(p) }, nil
		}
		if st, e := os.Stat(p); e == nil && time.Since(st.ModTime()) > 2*time.Minute {
			os.Remove(p)
			continue
		}
		time.Sleep(25 * time.Millisecond)
	}
	return nil, errors.New("gear: tables extraction lock busy")
}
