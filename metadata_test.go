package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"exposure-lens/internal/metadata"
)

func TestMetadataCommand(t *testing.T) {
	dir := t.TempDir()
	canary := "NEVER-EXPORT"
	name := filepath.Join(dir, canary+".dat")
	buf := []byte("%PDF-1.6\n/Author (" + canary + ")\n%%EOF")
	if e := os.WriteFile(name, buf, 0600); e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	rc := metadataCLI([]string{name, dir, name + ".missing"}, &out)
	if rc != 1 {
		t.Fatal(rc)
	}
	if strings.Contains(out.String(), canary) || strings.Contains(out.String(), dir) {
		t.Fatal("identifier in CLI report")
	}
	var results []metadata.Result
	if json.Unmarshal(out.Bytes(), &results) != nil || len(results) != 3 {
		t.Fatal("invalid report")
	}
	if results[0].Format != "PDF" || len(results[0].Fields) != 1 || results[0].Fields[0] != "identity" {
		t.Fatal(results[0])
	}
	for _, r := range results[1:] {
		if r.Coverage != "unavailable" {
			t.Fatal("missing or nonregular input accepted")
		}
	}
	now, e := os.ReadFile(name)
	if e != nil || !bytes.Equal(buf, now) {
		t.Fatal("input changed")
	}
	if metadataCLI(make([]string, 21), &out) != 2 || metadataCLI(nil, &out) != 2 {
		t.Fatal("batch limit")
	}
	budget := 1
	if r := screenFile(name, &budget); r.Reason != "limit" {
		t.Fatal("over budget file read")
	}
}
func TestExplicitFilesOnly(t *testing.T) {
	budget := metadata.MaxBatch
	for _, p := range []string{"", `\\example.invalid\folder\image.jpg`, "//example.invalid/folder/file.pdf"} {
		if r := screenFile(p, &budget); r.Reason != "unreadable" {
			t.Fatal("nonlocal name accepted")
		}
	}
	dir := t.TempDir()
	raw, e := os.ReadFile("cmd/pack/assets/samples.json")
	if e != nil {
		t.Fatal(e)
	}
	samples := map[string]string{}
	if err := json.Unmarshal(raw, &samples); err != nil {
		t.Fatal(err)
	}
	b, e := base64.StdEncoding.DecodeString(samples["Example photo.jpg"])
	if e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(dir, "unrelated.txt")
	if err := os.WriteFile(p, b, 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if metadataCLI([]string{p}, &out) != 0 || !strings.Contains(out.String(), "location") {
		t.Fatal("file signature ignored")
	}
	link := filepath.Join(dir, "redirect.jpg")
	if os.Symlink(p, link) == nil && screenFile(link, &budget).Coverage != "unavailable" {
		t.Fatal("link followed")
	}
}
