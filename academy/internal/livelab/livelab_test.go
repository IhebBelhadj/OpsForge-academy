package livelab

import (
	"os"
	"syscall"
	"testing"
)

// held reports whether another holder (a fresh open file, as another test process would have) is locked out.
func held(t *testing.T) bool {
	t.Helper()
	f, err := os.OpenFile(path(), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return true
	}
	_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	return false
}

func TestLockHoldsTheLabUntilTheTestEnds(t *testing.T) {
	t.Run("holder", func(t *testing.T) {
		Lock(t)
		if !held(t) {
			t.Fatal("another test process could take the lab")
		}
	})
	if held(t) {
		t.Fatal("the lab stays locked after the test that took it")
	}
}
