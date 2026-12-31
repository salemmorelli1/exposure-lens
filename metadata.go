package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"exposure-lens/internal/metadata"
)

// Set by the inspector build tag after the standalone HTML has been built.
var inspector []byte

func openInspector(base string) int {
	if len(inspector) == 0 {
		fmt.Println("To include the offline inspector, use bash build.sh or open the packaged HTML file.")
		return 2
	}
	if err := ensureDir(base); err != nil {
		return 2
	}
	root := filepath.Join(base, "ExposureLens")
	if err := os.Mkdir(root, 0700); err != nil && !os.IsExist(err) {
		return 2
	}
	if ensureDir(root) != nil {
		return 2
	}
	dir, err := os.MkdirTemp(root, "Inspector-")
	if err != nil || ensureDir(dir) != nil {
		return 2
	}
	file := filepath.Join(dir, "metadata.html")
	if writeExclusive(file, inspector) != nil {
		return 2
	}
	fmt.Println("The inspector runs in a browser. Choose files there. No report is saved automatically.")
	if !openLocal(file) {
		fmt.Println("Open", filepath.Join("%LOCALAPPDATA%", "ExposureLens", filepath.Base(dir), "metadata.html"))
	}
	return 0
}

// The command line is for explicit trusted local files. The browser tool also
// supports a system file picker and keeps names out of the shell's history.
func screenFile(name string, budget *int) metadata.Result {
	bad := metadata.Unavailable("unreadable")
	if name == "" || strings.HasPrefix(name, `\\`) || strings.HasPrefix(name, "//") {
		return bad
	}
	p, err := filepath.Abs(name)
	if err != nil || !localInput(p) || ensureDir(filepath.Dir(p)) != nil {
		return bad
	}
	info, err := os.Lstat(p)
	if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return bad
	}
	if info.Size() > metadata.MaxBytes || info.Size() > int64(*budget) {
		return metadata.Unavailable("limit")
	}
	f, err := os.Open(p)
	if err != nil {
		return bad
	}
	defer f.Close()
	current, err := f.Stat()
	if err != nil || !os.SameFile(info, current) || !current.Mode().IsRegular() {
		return bad
	}
	b, err := io.ReadAll(io.LimitReader(f, min(int64(metadata.MaxBytes), int64(*budget))+1))
	*budget -= len(b)
	if err != nil || int64(len(b)) != info.Size() {
		return bad
	}
	return metadata.Inspect(b)
}

func metadataCLI(paths []string, out io.Writer) int {
	if len(paths) == 0 || len(paths) > metadata.MaxFiles {
		return 2
	}
	rows := make([]metadata.Result, 0, len(paths))
	budget := metadata.MaxBatch
	code := 0
	for _, p := range paths {
		result := screenFile(p, &budget)
		if result.Coverage != "screened" {
			code = 1
		}
		rows = append(rows, result)
	}
	if err := json.NewEncoder(out).Encode(rows); err != nil {
		return 2
	}
	return code
}
