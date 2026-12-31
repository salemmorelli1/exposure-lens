# Windows PowerShell 5.1. Fragmented output preserves completed groups on timeout.
# All names are static. Only allow-listed numbers or null may leave this process.
$ErrorActionPreference = 'Stop'
$WarningPreference = 'SilentlyContinue'
$ProgressPreference = 'SilentlyContinue'
$InformationPreference = 'SilentlyContinue'

function Write-LensFacts([hashtable]$Facts) {
    $json = ConvertTo-Json -InputObject $Facts -Compress -Depth 2
    [Console]::Out.WriteLine($json)
    [Console]::Out.Flush()
}
function Get-LensBit($Value) {
    if ($null -eq $Value) { return $null }
    switch ([string]$Value) {
        'True'  { return 1 }
        'False' { return 0 }
        '1'     { return 1 }
        '0'     { return 0 }
        default { return $null }
    }
}
try {
    $pol = Get-ItemProperty -LiteralPath 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System'
    Write-LensFacts @{uac=(Get-LensBit $pol.EnableLUA); prompt=$pol.ConsentPromptBehaviorAdmin}
} catch {}
try {
    $profiles = @(Get-NetConnectionProfile -ErrorAction Stop)
    if ($profiles.Count -gt 0) {
        $seen = @{netPublic=0; netPrivate=0; netDomain=0}
        foreach ($p in $profiles) {
            switch ([string]$p.NetworkCategory) {
                'Public' { $seen.netPublic++ }
                'Private' { $seen.netPrivate++ }
                'DomainAuthenticated' { $seen.netDomain++ }
                default { throw 'Unknown profile' }
            }
        }
        Write-LensFacts $seen
    }
} catch {}
try {
    $fw = @{}
    foreach ($p in @(Get-NetFirewallProfile -PolicyStore ActiveStore -ErrorAction Stop)) {
        switch ([string]$p.Name) {
            'Public' { $fw.fwPublic = Get-LensBit $p.Enabled }
            'Private' { $fw.fwPrivate = Get-LensBit $p.Enabled }
            'Domain' { $fw.fwDomain = Get-LensBit $p.Enabled }
        }
    }
    Write-LensFacts $fw
} catch {}
try {
    $mp = Get-MpComputerStatus -ErrorAction Stop
    $active = $null
    if ($mp.AMRunningMode) { $active = [int]([string]$mp.AMRunningMode -eq 'Normal') }
    Write-LensFacts @{
        defenderNormal=$active
        avEnabled=(Get-LensBit $mp.AntivirusEnabled)
        realTime=(Get-LensBit $mp.RealTimeProtectionEnabled)
        signatureAge=$mp.AntivirusSignatureAge
        signatureStale=(Get-LensBit $mp.DefenderSignaturesOutOfDate)
    }
} catch {}
try {
    $system = New-Object -ComObject Microsoft.Update.SystemInfo
    Write-LensFacts @{restart=(Get-LensBit $system.RebootRequired)}
} catch {}
try {
    $server = Get-SmbServerConfiguration -ErrorAction Stop
    Write-LensFacts @{
        smb1=(Get-LensBit $server.EnableSMB1Protocol)
        encryptionRequired=(Get-LensBit $server.RejectUnencryptedAccess)
        encryptAll=(Get-LensBit $server.EncryptData)
    }
} catch {}
try {
    $all = @(Get-SmbShare -ErrorAction Stop)
    $drop = @($all | Where-Object { $_.Name -eq 'SalemDrop' })
    $d = @{dropCount=$drop.Count}
    if ($drop.Count -eq 1) { $d.dropEncrypted = Get-LensBit $drop[0].EncryptData }
    Write-LensFacts $d
    $untyped = @($all | Where-Object { ($null -eq $_.Special) -or
        ($_.Special -eq $false -and [string]$_.ShareType -notin @('FileSystemDirectory','PrintQueue','Device','IPC','0','1','2','3')) })
    if ($untyped.Count -gt 0) { throw 'Unsupported share provider' }
    $shares = @($all | Where-Object { $_.Special -eq $false -and [string]$_.ShareType -in @('FileSystemDirectory','0') })
    Write-LensFacts @{shareCount=$shares.Count}
    if ($shares.Count -gt 0 -and $shares.Count -le 64) {
        $broad = @{}
        # Resolve only built-in principals to localized names, never enumerate users.
        foreach ($sid in @('S-1-1-0','S-1-5-7','S-1-5-11','S-1-5-32-545','S-1-5-32-546')) {
            $principal = [System.Security.Principal.SecurityIdentifier]::new($sid)
            $alias = $principal.Translate([System.Security.Principal.NTAccount]).Value
            $broad[$sid] = $true
            $broad[$alias] = $true
        }
        $writes = 0
        $reads = 0
        foreach ($share in $shares) {
            $entries = @(Get-SmbShareAccess -InputObject $share -ErrorAction Stop)
            if ($entries.Count -eq 0) { throw 'Empty access list' }
            $read = $false
            $write = $false
            foreach ($ace in $entries) {
                if (-not $ace.AccountName) { throw 'Unknown principal' }
                if ([string]$ace.AccessControlType -notin @('Allow','Deny')) { throw 'Unknown rule' }
                if ([string]$ace.AccessControlType -eq 'Allow' -and $broad.ContainsKey([string]$ace.AccountName)) {
                    switch ([string]$ace.AccessRight) {
                        'Full' { $write = $true }
                        'Change' { $write = $true }
                        'Read' { $read = $true }
                        default { throw 'Unknown access type' }
                    }
                }
            }
            if ($write) { $writes++ }
            elseif ($read) { $reads++ }
        }
        Write-LensFacts @{broadWrite=$writes; broadRead=$reads}
    }
} catch {}

# Local Windows Update history only. No Search(), downloads or installs.
try {
    $session = New-Object -ComObject Microsoft.Update.Session
    $searcher = $session.CreateUpdateSearcher()
    $searcher.Online = $false
    $count = [Math]::Min([int]$searcher.GetTotalHistoryCount(), [int]50)
    $installations = 0
    $setbacks = 0
    if ($count -gt 0) {
        $history = $searcher.QueryHistory(0,$count)
        $since = [DateTime]::UtcNow.AddDays(-14)
        foreach ($entry in $history) {
            if ([int]$entry.Operation -ne 1) { continue }
            if ($null -eq $entry.Date -or $null -eq $entry.ResultCode) { throw 'Incomplete update' }
            if ([datetime]$entry.Date -ge $since) {
                $installations++
                if ([int]$entry.ResultCode -ne 2) { $setbacks++ }
            }
        }
    }
    Write-LensFacts @{updateEvents=$installations; updateIssues=$setbacks}
} catch {}
