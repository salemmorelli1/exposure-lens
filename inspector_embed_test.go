//go:build inspector

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"os"
	"testing"
)

func TestOfflineInspector(t *testing.T) {
	html, err := os.ReadFile("build/Exposure-Lens-Metadata.html")
	if err != nil || len(html) == 0 || !bytes.Equal(html, inspector) {
		t.Fatal("embedded and separate inspectors differ")
	}
	for _, s := range []string{"connect-src 'none'", "worker-src blob:", "form-action 'none'", "Exposure Lens", "%%WASM%%"} {
		if bytes.Contains(html, []byte(s)) == (s == "%%WASM%%") {
			t.Fatal("unexpected asset policy", s)
		}
	}
	for _, bad := range []string{"<script src=", "fetch(", "XMLHttpRequest", "localStorage", "sessionStorage", "sendBeacon", "<iframe", "sourceMappingURL", "innerHTML"} {
		if bytes.Contains(html, []byte(bad)) {
			t.Fatal("unexpected external dependency, storage or markup sink", bad)
		}
	}
	_, rest, ok := bytes.Cut(html, []byte("<script>"))
	js, _, done := bytes.Cut(rest, []byte("</script>"))
	sum := sha256.Sum256(js)
	if !ok || !done || !bytes.Contains(html, []byte("'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'")) {
		t.Fatal("inline script hash mismatch")
	}
}
