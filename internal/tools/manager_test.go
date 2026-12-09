package tools

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
)

// TestLocateConcurrent guards against the unsynchronized cache map: when the
// boot-time probe misses (ffmpeg installed after the daemon started), the
// first concurrent jobs all discover + write the cache at once. Run with
// -race to catch a regression.
func TestLocateConcurrent(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake ffmpeg is a POSIX shell script")
	}
	dir := t.TempDir()
	script := "#!/bin/sh\necho 'ffmpeg version 6.1-test Copyright (c) the FFmpeg developers'\n"
	if err := os.WriteFile(filepath.Join(dir, "ffmpeg"), []byte(script), 0o755); err != nil {
		t.Fatalf("write fake ffmpeg: %v", err)
	}
	t.Setenv("PATH", dir)

	m := New()
	const workers = 8
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tool, err := m.Locate(context.Background(), "ffmpeg")
			if err != nil {
				errs <- err
				return
			}
			if tool.Version != "6.1-test" {
				t.Errorf("version = %q, want %q", tool.Version, "6.1-test")
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("Locate: %v", err)
	}
}
