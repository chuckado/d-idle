//go:build unix

package gear

import (
	"os"
	"syscall"
)

// lockDir takes an exclusive flock on a lock file in dir and returns the release function.
func lockDir(dir string) (func(), error) {
	f, err := os.OpenFile(dir+string(os.PathSeparator)+"extract.lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, err
	}
	return func() { syscall.Flock(int(f.Fd()), syscall.LOCK_UN); f.Close() }, nil
}
