package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

//go:embed collect.ps1
var collector string

type bounded struct {
	data     bytes.Buffer
	overflow bool
}

func (w *bounded) Write(p []byte) (int, error) {
	if w.overflow || w.data.Len()+len(p) > 32768 {
		w.overflow = true
		return len(p), nil
	}
	return w.data.Write(p)
}

// Facts is the only information allowed across the Windows adapter boundary.
// Absent values stay unknown. Numeric zero is never a substitute for a missing reading.
type Facts map[string]int

var limits = map[string]int{
	"netPublic": 4096, "netPrivate": 4096, "netDomain": 4096,
	"uac": 1, "prompt": 5, "fwPublic": 1, "fwPrivate": 1, "fwDomain": 1,
	"defenderNormal": 1, "avEnabled": 1, "realTime": 1, "signatureStale": 1, "signatureAge": 36500,
	"restart": 1, "updateEvents": 50, "updateIssues": 50,
	"smb1": 1, "encryptAll": 1, "encryptionRequired": 1,
	"shareCount": 65535, "dropCount": 65535, "dropEncrypted": 1, "broadRead": 64, "broadWrite": 64,
}

func decodeFacts(raw []byte) Facts {
	out := Facts{}
	if len(raw) > 32768 {
		return out
	}
	seen := map[string]bool{}
	for _, line := range bytes.Split(raw, []byte{'\n'}) {
		line = bytes.TrimSpace(bytes.TrimPrefix(line, []byte{0xef, 0xbb, 0xbf}))
		if len(line) == 0 || len(line) > 2048 {
			continue
		}
		d := json.NewDecoder(bytes.NewReader(line))
		d.UseNumber()
		if t, err := d.Token(); err != nil || t != json.Delim('{') {
			continue
		}
		local := Facts{}
		keys := map[string]bool{}
		valid := true
		for d.More() {
			t, err := d.Token()
			k, ok := t.(string)
			max, allowed := limits[k]
			if err != nil || !ok || !allowed || keys[k] {
				valid = false
				break
			}
			keys[k] = true
			v, err := d.Token()
			if err != nil {
				valid = false
				break
			}
			if v == nil {
				continue
			}
			n, ok := v.(json.Number)
			if !ok {
				valid = false
				break
			}
			a, err := strconv.Atoi(n.String())
			if err == nil && a >= 0 && a <= max {
				local[k] = a
			}
		}
		if !valid {
			continue
		}
		if t, err := d.Token(); err != nil || t != json.Delim('}') {
			continue
		}
		if _, err := d.Token(); err != io.EOF {
			continue
		}
		for k := range keys {
			if seen[k] {
				delete(out, k)
				continue
			}
			seen[k] = true
			if n, ok := local[k]; ok {
				out[k] = n
			}
		}
	}
	return out
}

func (f Facts) has(keys ...string) bool {
	for _, k := range keys {
		if _, ok := f[k]; !ok {
			return false
		}
	}
	return true
}
func (f Facts) bit(key string) bool { return f.has(key) && f[key] == 1 }

func collect() (Facts, bool) {
	dir, err := systemDir()
	if err != nil {
		return Facts{}, true
	}
	home := filepath.Join(dir, "WindowsPowerShell", "v1.0")
	ctx, cancel := context.WithTimeout(context.Background(), 75*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(home, "powershell.exe"), "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", collector)
	cmd.Dir = dir
	cmd.WaitDelay = 2 * time.Second
	// Scope module resolution to Windows. Nothing is changed in the parent process.
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if !strings.EqualFold(key, "PSModulePath") && !strings.EqualFold(key, "PATH") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, "PSModulePath="+filepath.Join(home, "Modules"), "PATH="+dir+";"+home)
	cmd.Stderr = io.Discard
	var sink bounded
	cmd.Stdout = &sink
	err = cmd.Run()
	if sink.overflow {
		return Facts{}, true
	}
	f := decodeFacts(sink.data.Bytes())
	return f, err != nil || len(f) == 0
}

func demoFacts() Facts {
	return Facts{
		"netPublic": 1, "netPrivate": 0, "netDomain": 0, "fwPublic": 0, "fwPrivate": 1, "fwDomain": 1,
		"defenderNormal": 1, "avEnabled": 1, "realTime": 1, "signatureAge": 1, "signatureStale": 0,
		"restart": 1, "updateEvents": 8, "updateIssues": 0,
		"uac": 1, "prompt": 5, "smb1": 0, "encryptionRequired": 1, "encryptAll": 0,
		"shareCount": 1, "dropCount": 1, "dropEncrypted": 1,
		// Simulate an account without permission to read a share access list.
	}
}
