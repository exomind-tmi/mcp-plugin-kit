// Command mkzip zips a directory the way Claude Desktop accepts plugins:
// entry names relative to the directory, without a "./" prefix, and Unix
// modes so Linux executables keep their exec bit. No zip tool is needed. With
// -stable the bytes depend only on the names and contents of the files: no
// times and no compression, whose output may change with the Go version.
//
//	go run ./cmd/mkzip [-stable] [-x entry]... out.zip dir
package main

import (
	"archive/zip"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	var execs multi
	flag.Var(&execs, "x", "entry to mark executable (0755); repeatable")
	stable := flag.Bool("stable", false, "write the same bytes for the same files")
	flag.Parse()
	if flag.NArg() != 2 {
		fmt.Fprintln(os.Stderr, "usage: mkzip [-stable] [-x entry]... out.zip dir")
		os.Exit(2)
	}
	if err := run(flag.Arg(0), flag.Arg(1), execs, *stable); err != nil {
		fmt.Fprintln(os.Stderr, "mkzip:", err)
		os.Exit(1)
	}
}

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

func run(out, dir string, execs []string, stable bool) error {
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(f)
	marked := map[string]bool{}
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(rel)
		mode := fs.FileMode(0o644)
		for _, x := range execs {
			if x == name {
				mode = 0o755
				marked[name] = true
			}
		}
		return add(zw, p, name, mode, stable)
	})
	if err == nil {
		for _, x := range execs {
			if !marked[x] {
				err = fmt.Errorf("executable entry %q not found in %s", x, dir)
			}
		}
	}
	if cerr := zw.Close(); err == nil {
		err = cerr
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

func add(zw *zip.Writer, path, name string, mode fs.FileMode, stable bool) error {
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	hdr := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: st.ModTime()}
	if stable {
		hdr.Method, hdr.Modified = zip.Store, time.Time{}
	}
	hdr.SetMode(mode)
	w, err := zw.CreateHeader(hdr)
	if err != nil {
		return err
	}
	src, err := os.Open(path)
	if err != nil {
		return err
	}
	defer src.Close()
	_, err = io.Copy(w, src)
	return err
}
