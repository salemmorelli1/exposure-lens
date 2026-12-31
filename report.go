package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed ui/report.html
var page string

//go:embed ui/style.css
var styles string

//go:embed ui/report.js
var script string

func render(r Report) ([]byte, error) {
	// Embed only compiled-in assets. All report text passes through contextual escaping.
	src := strings.Replace(page, "/*STYLE*/", styles, 1)
	src = strings.Replace(src, "/*SCRIPT*/", script, 1)
	t, err := template.New("report").Parse(src)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	err = t.Execute(&b, r)
	return b.Bytes(), err
}

func ensureDir(path string) error {
	if !filepath.IsAbs(path) {
		return errors.New("relative report path")
	}
	for p := path; ; p = filepath.Dir(p) {
		if !ordinary(p) {
			return errors.New("missing or redirected directory")
		}
		if filepath.Dir(p) == p {
			return nil
		}
	}
}

func writeExclusive(path string, b []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func saveReport(base string, r Report) (string, error) {
	view, err := render(r)
	if err != nil {
		return "", err
	}
	summary, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", err
	}
	summary = append(summary, '\n')
	root := filepath.Clean(base)
	if err = ensureDir(root); err != nil {
		return "", err
	}
	kind := "Reports"
	if r.Example {
		kind = "Examples"
	}
	for _, name := range []string{"ExposureLens", kind} {
		root = filepath.Join(root, name)
		if err = os.Mkdir(root, 0700); err != nil && !os.IsExist(err) {
			return "", err
		}
		if err = ensureDir(root); err != nil {
			return "", err
		}
	}
	at, err := time.Parse(time.RFC3339, r.Generated)
	if err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(root, at.UTC().Format("20060102-150405Z-"))
	if err != nil {
		return "", err
	}
	if err = ensureDir(dir); err != nil {
		return "", err
	}
	checksums := fmt.Sprintf("%x  report.html\n%x  report.json\n", sha256.Sum256(view), sha256.Sum256(summary))
	for _, item := range []struct {
		name string
		data []byte
	}{
		{"report.html", view}, {"report.json", summary}, {"SHA256SUMS.txt", []byte(checksums)},
	} {
		if err = writeExclusive(filepath.Join(dir, item.name), item.data); err != nil {
			return "", err
		}
	}
	return dir, nil
}
