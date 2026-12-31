package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func TestReports(t *testing.T) {
	base := t.TempDir()
	r := assessment(demoFacts(), instant, true, false, nil)
	dir, err := saveReport(base, r)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(filepath.Dir(dir)) != "Examples" {
		t.Fatal("demo mixed with real reports")
	}
	html := read(t, filepath.Join(dir, "report.html"))
	raw := read(t, filepath.Join(dir, "report.json"))
	manifest := read(t, filepath.Join(dir, "SHA256SUMS.txt"))
	var restored Report
	if json.Unmarshal(raw, &restored) != nil || !restored.Example || restored.Coverage != 12 {
		t.Fatal("invalid machine report")
	}
	if fmt.Sprintf("%x  report.html\n%x  report.json\n", sha256.Sum256(html), sha256.Sum256(raw)) != string(manifest) {
		t.Fatal("checksum failure")
	}
	for _, txt := range []string{"connect-src 'none'", "No device checked", "SalemDrop exchange", "How to verify", "Public firewall"} {
		if !bytes.Contains(html, []byte(txt)) {
			t.Fatalf("missing %s", txt)
		}
	}
	for _, secret := range []string{base, "https://", "http://localhost", "ZgotmplZ", "/*SCRIPT*/", "/*STYLE*/", "<iframe", "fetch(", "localStorage", "XMLHttpRequest"} {
		if bytes.Contains(html, []byte(secret)) || bytes.Contains(raw, []byte(secret)) {
			t.Fatal("unexpected strings in report")
		}
	}
	next, err := saveReport(base, r)
	if err != nil || dir == next {
		t.Fatal("report overwritten")
	}
	if err = writeExclusive(filepath.Join(dir, "report.json"), nil); err == nil {
		t.Fatal("overwriting permitted")
	}
	if !bytes.Equal(read(t, filepath.Join(dir, "report.json")), raw) {
		t.Fatal("original changed")
	}
}
func TestInterruptedCollection(t *testing.T) {
	records := decodeFacts([]byte(`{"fwPrivate":0}
{"netPublic":1,
provider error PRIVATE-CANARY`))
	r := assessment(records, instant, false, true, nil)
	if r.Coverage != 1 || r.Counts[unknown] != 12 {
		t.Fatal("false assurance on interrupted scan")
	}
	dir, err := saveReport(t.TempDir(), r)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(filepath.Dir(dir)) != "Reports" {
		t.Fatal("wrong path")
	}
	html := read(t, filepath.Join(dir, "report.html"))
	raw := read(t, filepath.Join(dir, "report.json"))
	if !bytes.Contains(html, []byte("Collection was interrupted")) || bytes.Contains(html, []byte("PRIVATE-CANARY")) || bytes.Contains(raw, []byte("PRIVATE-CANARY")) {
		t.Fatal("unsafe output")
	}
}
func TestInjection(t *testing.T) {
	r := snapshot(demoFacts())
	r.Checks[0].Title = "</article><script>marker()</script>"
	buf, err := render(r)
	if err != nil || strings.Contains(string(buf), "<script>marker") || !strings.Contains(string(buf), "&lt;script&gt;") {
		t.Fatal("text escaping failed")
	}
}
func TestReportRootGuard(t *testing.T) {
	r := snapshot(demoFacts())
	if _, err := saveReport("relative", r); err == nil {
		t.Fatal("relative root")
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "ExposureLens"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := saveReport(root, r); err == nil {
		t.Fatal("unexpected path type")
	}
}
func TestRejectSymlink(t *testing.T) {
	root := t.TempDir()
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "ExposureLens")); err != nil {
		t.Skip("symbolic link creation unavailable")
	}
	if _, err := saveReport(root, snapshot(demoFacts())); err == nil {
		t.Fatal("followed a redirected report path")
	}
}
func TestNoUnrequestedLiveInput(t *testing.T) {
	if run([]string{"help"}) != 0 || run([]string{"--remote"}) != 2 || run([]string{"check", "otherPC"}) != 2 {
		t.Fatal("unsupported input")
	}
}
