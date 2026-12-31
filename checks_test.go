package main

import (
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

var instant = time.Date(2026, 12, 31, 8, 0, 0, 0, time.UTC)

func snapshot(f Facts) Report { return assessment(f, instant, false, false, nil) }
func lookup(t *testing.T, r Report, id string) Finding {
	t.Helper()
	for _, c := range r.Checks {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("no check %s", id)
	return Finding{}
}

func TestDemoContract(t *testing.T) {
	r := assessment(demoFacts(), instant, true, false, nil)
	if !r.Example || r.Coverage != 12 || len(r.Checks) != 13 || !reflect.DeepEqual(r.Counts, map[string]int{priority: 1, review: 3, unknown: 1, clear: 8}) {
		t.Fatal(r.Counts)
	}
	if !sort.SliceIsSorted(r.Checks, func(i, j int) bool { return ranks[r.Checks[i].Status] < ranks[r.Checks[j].Status] }) {
		t.Fatal("inconsistent order")
	}
}

func TestManualFallbackForEveryCheck(t *testing.T) {
	r := snapshot(Facts{})
	if r.Counts[unknown] != 13 || r.Coverage != 0 {
		t.Fatal(r.Counts)
	}
	ids := map[string]bool{}
	for _, c := range r.Checks {
		if ids[c.ID] {
			t.Fatalf("duplicate %s", c.ID)
		}
		ids[c.ID] = true
		for _, s := range []string{c.ID, c.Setting, c.Meaning, c.Next, c.Verify, c.Evidence, c.Source, c.Title, c.Category} {
			if strings.TrimSpace(s) == "" {
				t.Fatal(c.ID)
			}
		}
	}
}
func TestEvidenceRules(t *testing.T) {
	for _, row := range []struct {
		name, id string
		facts    Facts
		want     string
	}{
		{"firewall active", "FW-Public", Facts{"fwPublic": 0, "netPublic": 1}, priority},
		{"firewall inactive", "FW-Domain", Facts{"fwDomain": 0, "netDomain": 0}, review},
		{"no firewall data", "FW-Private", Facts{"netPrivate": 1}, unknown},
		{"configured profile", "FW-Private", Facts{"fwPrivate": 1}, clear},
		{"partial network", "NET-01", Facts{"netPrivate": 0}, unknown},
		{"offline", "NET-01", Facts{"netPublic": 0, "netPrivate": 0, "netDomain": 0}, unknown},
		{"private trust review", "NET-01", Facts{"netPublic": 0, "netPrivate": 1, "netDomain": 0}, review},
		{"passive antivirus", "AV-01", Facts{"defenderNormal": 0, "avEnabled": 0, "realTime": 0}, unknown},
		{"nonprimary signature", "AV-02", Facts{"defenderNormal": 0, "signatureAge": 12}, unknown},
		{"active disabled", "AV-01", Facts{"defenderNormal": 1, "avEnabled": 1, "realTime": 0}, priority},
		{"missing provider", "AV-01", Facts{"realTime": 0}, unknown},
		{"explicit stale", "AV-02", Facts{"defenderNormal": 1, "avEnabled": 1, "signatureStale": 1, "signatureAge": 1}, priority},
		{"threshold", "AV-02", Facts{"defenderNormal": 1, "avEnabled": 1, "signatureAge": 3}, clear},
		{"old definitions", "AV-02", Facts{"defenderNormal": 1, "avEnabled": 1, "signatureAge": 4}, review},
		{"no signature age", "AV-02", Facts{"defenderNormal": 1, "avEnabled": 1}, unknown},
		{"elevate silently", "AC-01", Facts{"uac": 1, "prompt": 0}, priority},
		{"disabled UAC", "AC-01", Facts{"uac": 0}, priority},
		{"missing UAC property", "AC-01", Facts{"uac": 1}, unknown},
		{"no restart", "UP-01", Facts{"restart": 0}, clear},
		{"pending restart", "UP-01", Facts{"restart": 1}, review},
		{"history blank", "UP-02", Facts{"updateEvents": 0, "updateIssues": 0}, unknown},
		{"failure recorded", "UP-02", Facts{"updateEvents": 3, "updateIssues": 1}, review},
		{"impossible history", "UP-02", Facts{"updateEvents": 2, "updateIssues": 4}, unknown},
		{"legacy SMB", "SMB-01", Facts{"smb1": 1}, priority},
		{"custom share", "SMB-02", Facts{"shareCount": 1}, review},
		{"no custom shares", "SMB-03", Facts{"shareCount": 0}, clear},
		{"restricted ACL", "SMB-03", Facts{"shareCount": 1}, unknown},
		{"ACL too many", "SMB-03", Facts{"shareCount": 65}, unknown},
		{"ACL incoherent", "SMB-03", Facts{"shareCount": 1, "broadWrite": 2, "broadRead": 0}, unknown},
		{"broad write", "SMB-03", Facts{"shareCount": 1, "broadWrite": 1, "broadRead": 0}, priority},
		{"broad read", "SMB-03", Facts{"shareCount": 1, "broadWrite": 0, "broadRead": 1}, review},
		{"restricted to named accounts", "SMB-03", Facts{"shareCount": 1, "broadWrite": 0, "broadRead": 0}, clear},
		{"exchange absent", "SMB-04", Facts{"dropCount": 0}, clear},
		{"server-wide encryption", "SMB-04", Facts{"dropCount": 1, "encryptAll": 1, "encryptionRequired": 1}, review},
		{"encrypted share", "SMB-04", Facts{"dropCount": 1, "dropEncrypted": 1, "encryptionRequired": 1}, review},
		{"no enforcement", "SMB-04", Facts{"dropCount": 1, "dropEncrypted": 1, "encryptionRequired": 0}, priority},
		{"exchange not encrypted", "SMB-04", Facts{"dropCount": 1, "dropEncrypted": 0, "encryptAll": 0}, priority},
		{"partial exchange", "SMB-04", Facts{"dropCount": 1, "dropEncrypted": 0}, unknown},
		{"multiple exchange scopes", "SMB-04", Facts{"dropCount": 2}, review},
	} {
		t.Run(row.name, func(t *testing.T) {
			if got := lookup(t, snapshot(row.facts), row.id).Status; got != row.want {
				t.Fatalf("%s wanted %s", got, row.want)
			}
		})
	}
}
func TestPriorStatus(t *testing.T) {
	f := demoFacts()
	prev := snapshot(f)
	f["fwPublic"] = 1
	after := assessment(f, instant.Add(time.Minute), false, false, &prev)
	if after.Changes != 1 || lookup(t, after, "FW-Public").Previous != priority || lookup(t, after, "FW-Public").Status != clear {
		t.Fatal("recheck lost status")
	}
	if lookup(t, prev, "FW-Public").Status != priority {
		t.Fatal("mutated earlier report")
	}
	if r := assessment(f, instant, true, false, &prev); r.PreviousRun != "" || r.Changes != 0 {
		t.Fatal("mixed examples with a real run")
	}
}
func TestParsing(t *testing.T) {
	for _, e := range []struct {
		name, raw string
		want      Facts
	}{
		{"numeric", `{"restart":0,"updateEvents":37,"broadRead":null}`, Facts{"restart": 0, "updateEvents": 37}},
		{"boolean", `{"restart":true}`, Facts{}},
		{"text", `{"restart":"0"}`, Facts{}},
		{"unknown key", `{"fwPrivate":1,"host":"identity"}`, Facts{}},
		{"unexpected nested content", `{"uac":{"value":1}}`, Facts{}},
		{"bad range", `{"restart":8,"uac":-1,"signatureAge":65535}`, Facts{}},
		{"too large", strings.Repeat("x", 33000), Facts{}},
		{"duplicate key", `{"restart":0,"restart":1}`, Facts{}},
		{"duplicate reading", `{"smb1":1}
{"smb1":1}`, Facts{}},
		{"trailing input", `{"restart":0} extra`, Facts{}},
		{"partial input", `{"netPublic":1}
{"smb1":`, Facts{"netPublic": 1}},
		{"error lines", "provider unavailable\r\n{\"fwDomain\":0}\r\n", Facts{"fwDomain": 0}},
	} {
		t.Run(e.name, func(t *testing.T) {
			if got := decodeFacts([]byte(e.raw)); !reflect.DeepEqual(got, e.want) {
				t.Fatalf("expected %v got %v", e.want, got)
			}
		})
	}
}

func TestCollectorLimits(t *testing.T) {
	var b bounded
	_, _ = b.Write([]byte("abc"))
	_, _ = b.Write(make([]byte, 32768))
	if !b.overflow || b.data.Len() != 3 {
		t.Fatal("collector output limit")
	}
	if len(collector) > 15000 {
		t.Fatal("oversized script")
	}
	for _, blocked := range []string{"set-", "new-smbshare", "remove-", "start-process", "invoke-webrequest", "invoke-restmethod", "invoke-expression", "-executionpolicy", "-encodedcommand", ".search(", "downloadfile", "get-credential"} {
		if strings.Contains(strings.ToLower(collector), blocked) {
			t.Fatalf("review collector command %s", blocked)
		}
	}
}
