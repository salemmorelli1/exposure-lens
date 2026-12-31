package main

import (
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
 throw 'Simulated unavailable provider'
}
`
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(sys, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", fixture+collector)
	raw, err := cmd.Output()
	if err != nil {
		t.Fatal("Windows PowerShell fixture did not run")
	}
	facts := decodeFacts(raw)
	for key, want := range (Facts{"fwPublic": 0, "fwPrivate": 1, "fwDomain": 1, "netPublic": 1, "netPrivate": 0, "uac": 1, "prompt": 5, "avEnabled": 1, "signatureAge": 1, "realTime": 1, "defenderNormal": 1, "restart": 1, "smb1": 0, "dropCount": 1, "dropEncrypted": 1, "encryptionRequired": 1, "shareCount": 1, "broadWrite": 1, "broadRead": 0}) {
		if got, ok := facts[key]; !ok || got != want {
			t.Errorf("unexpected value for %s", key)
		}
	}
	if facts.has("updateEvents") {
		t.Fatal("provider failure should produce no history")
	}
}
