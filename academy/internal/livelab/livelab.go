// Package livelab serializes the tests that use the real OpsForge lab (ACADEMY_OPSFORGE_URL): go test runs packages
// in parallel processes, and OpsForge runs one lab job at a time and a sandbox with faults alone, so two packages'
// live tests would refuse each other at any call. Test helpers only.
package livelab

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func path() string { return filepath.Join(os.TempDir(), "academy-live-lab.lock") }

// Lock waits until no other test process holds the live lab, then holds it until t ends.
func Lock(t testing.TB) {
	t.Helper()
	f, err := os.OpenFile(path(), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		_ = f.Close()
	})
}
