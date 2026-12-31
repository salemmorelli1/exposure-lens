// Command pack assembles a single offline page with no request-time dependencies.
// Run from the source root. The WebAssembly runtime comes from this Go toolchain.
package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed assets/*
var files embed.FS

func check(e error) {
	if e != nil {
		panic(e)
	}
}
func asset(s string) string {
	b, e := files.ReadFile("assets/" + s)
	check(e)
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}
func main() {
	wasm, e := os.ReadFile("build/inspector.wasm")
	check(e)
	rt, e := os.ReadFile(filepath.Join(runtime.GOROOT(), "lib", "wasm", "wasm_exec.js"))
	check(e)
	license, e := os.ReadFile("docs/GO-LICENSE.txt")
	check(e)
	var buf bytes.Buffer
	z := gzip.NewWriter(&buf)
	_, e = z.Write(wasm)
	check(e)
	check(z.Close())
	b64 := base64.StdEncoding.EncodeToString
	worker := strings.ReplaceAll(string(rt), "\r\n", "\n") + "\n" + asset("worker.js")
	ui := asset("app.js")
	for _, s := range []string{worker, ui} {
		if strings.Contains(strings.ToLower(s), "</script") {
			panic("unsafe script terminator")
		}
	}
	sum := sha256.Sum256([]byte(ui))
	html := strings.NewReplacer("%%HASH%%", b64(sum[:]), "%%SAMPLES%%", asset("samples.json"), "%%CSS%%", asset("style.css"), "%%APP%%", ui,
		"%%WASM%%", b64(buf.Bytes()), "%%WORKER%%", worker, "%%LICENSE%%", strings.ReplaceAll(string(license), "\r\n", "\n")).Replace(asset("index.html"))
	if strings.Contains(html, "%%") {
		panic("unresolved template token")
	}
	check(os.WriteFile("build/Exposure-Lens-Metadata.html", []byte(html), 0644))
	fmt.Println("Built standalone inspector")
}
