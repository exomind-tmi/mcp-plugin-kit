package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The bundle of a plugin is committed and compared byte for byte in CI, so
// -stable must give these bytes on every OS and Go version, whatever the times.
func TestStableBytes(t *testing.T) {
	const want = "590bf2589caa86b1c906d8d012e47ec0233459b8348d4f15c4a8d4d4d70d58e3"
	for _, mtime := range []time.Time{time.Unix(1e9, 0), time.Unix(1.7e9, 0)} {
		dir := t.TempDir()
		for name, content := range map[string]string{"manifest.json": "{}\n", "scripts/launch": "#!/bin/sh\n"} {
			p := filepath.Join(dir, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Chtimes(p, mtime, mtime); err != nil {
				t.Fatal(err)
			}
		}
		out := filepath.Join(t.TempDir(), "out.zip")
		if err := run(out, dir, nil, true); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(b)
		if got := hex.EncodeToString(sum[:]); got != want {
			t.Errorf("files of %v: sha256 %s, want %s", mtime.UTC(), got, want)
		}
	}
}
