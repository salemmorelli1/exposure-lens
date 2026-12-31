package main

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Windows runners use their PowerShell parser and fake providers. No host inventory
// is required. The fixture functions exist only in this child process.
func TestPowerShellFixture(t *testing.T) {
	sys, err := systemDir()
	if err != nil {
		t.Fatal(err)
	}
	fixture := `
$script:historyRequested = $false
function Get-ItemProperty { [pscustomobject]@{EnableLUA=1;ConsentPromptBehaviorAdmin=5} }
function Get-NetConnectionProfile { [pscustomobject]@{NetworkCategory='Public'} }
function Get-NetFirewallProfile {
    [pscustomobject]@{Name='Public';Enabled=$false}
    [pscustomobject]@{Name='Domain';Enabled=$true}
    [pscustomobject]@{Name='Private';Enabled=$true}
}
function Get-MpComputerStatus { [pscustomobject]@{AMRunningMode='Normal';AntivirusEnabled=$true;RealTimeProtectionEnabled=$true;AntivirusSignatureAge=1;DefenderSignaturesOutOfDate=$false} }
function Get-SmbServerConfiguration { [pscustomobject]@{EnableSMB1Protocol=$false;RejectUnencryptedAccess=$true;EncryptData=$false} }
function Get-SmbShare {
   [pscustomobject]@{Name='SalemDrop';Special=$false;ShareType='FileSystemDirectory';EncryptData=$true}
   [pscustomobject]@{Name='ADMIN$';Special=$true;ShareType='FileSystemDirectory';EncryptData=$false}
}
function Get-SmbShareAccess { [pscustomobject]@{AccountName='S-1-1-0';AccessControlType='Allow';AccessRight='Change'} }
function New-Object {
 param([string]$ComObject)
 if($ComObject -eq 'Microsoft.Update.SystemInfo') { return [pscustomobject]@{RebootRequired=$true} }
 if($ComObject -eq 'Microsoft.Update.Session') { $script:historyRequested = $true }
 throw 'Simulated unavailable provider'
}
`
	// Finish with a positive assertion. The deliberately failing last provider
	// can leave Windows PowerShell's last-command status false even after catch.
	finish := `
if (-not $script:historyRequested) { throw 'Missing update-history request' }
[Console]::Out.WriteLine('END-OF-FIXTURE')
`
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(sys, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", fixture+collector+finish)
	raw, err := cmd.Output()
	if err != nil {
		t.Fatalf("Windows PowerShell fixture did not finish (%v, %d bytes of simulated output)", err, len(raw))
	}
	raw = bytes.TrimSpace(raw)
	marker := []byte("END-OF-FIXTURE")
	if !bytes.HasSuffix(raw, marker) {
		t.Fatal("Windows PowerShell fixture did not reach its final assertion")
	}
	facts := decodeFacts(bytes.TrimSuffix(raw, marker))
	for key, want := range (Facts{"fwPublic": 0, "fwPrivate": 1, "fwDomain": 1, "netPublic": 1, "netPrivate": 0, "uac": 1, "prompt": 5, "avEnabled": 1, "signatureAge": 1, "realTime": 1, "defenderNormal": 1, "restart": 1, "smb1": 0, "dropCount": 1, "dropEncrypted": 1, "encryptionRequired": 1, "shareCount": 1, "broadWrite": 1, "broadRead": 0}) {
		if got, ok := facts[key]; !ok || got != want {
			t.Errorf("unexpected value for %s", key)
		}
	}
	if facts.has("updateEvents") || facts.has("updateIssues") {
		t.Fatal("provider failure should produce no history")
	}
}
