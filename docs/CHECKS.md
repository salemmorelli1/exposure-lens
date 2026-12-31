# Check definitions and limits

## Coverage

| ID | Local signal | Decision |
| --- | --- | --- |
| FW-Public | Public profile in effective firewall policy | Off gets Action for an active Public connection, otherwise Review. |
| FW-Private | Private profile in effective firewall policy | Off gets Action for an active Private connection, otherwise Review. |
| FW-Domain | Domain profile in effective firewall policy | Off gets Action for an active domain connection, otherwise Review. |
| NET-01 | Counts of active profiles by category | Confirm trust for Private networks. No usable connection data yields Unknown. |
| AV-01 | Defender normal mode, enabled status and real-time protection | Real-time protection off in active Defender gets Action. Passive or unconfirmed status yields Unknown. |
| AV-02 | Antivirus signature age and stale flag | Defender's stale flag gets Action. More than three days gets Review. This threshold is an app heuristic. |
| AC-01 | UAC master policy and administrator prompt setting | A disabled master switch or silent elevation gets Action. |
| UP-01 | Windows Update Agent restart flag | A pending restart gets Review. |
| UP-02 | Up to 50 most recent local update events, installations within 14 days | Any result other than full success gets Review. No installation attempts yields Unknown. |
| SMB-01 | SMBv1 server setting | Enabled gets Action. The client feature is outside this check. |
| SMB-02 | Non-special SMB file shares | Confirm the purpose of any configured shares. Standard administrative shares are excluded. |
| SMB-03 | Allow entries on up to 64 non-special file shares | Broad Change or Full gets Action. Broad Read gets Review. Incomplete access lists yield Unknown. |
| SMB-04 | SalemDrop share, per-share or server encryption, rejection of unencrypted clients | A confirmed gap in the encryption requirement gets Action. An encrypted exchange gets Review until closed. Missing policy data can yield Unknown. |

Unknown readings normally stay unknown. An observed issue can take precedence over missing context. A firewall being off, for example, still warrants review when the active network category is unavailable.

## Interpretation

The file-share permission check looks for the well-known local identities Everyone, Anonymous Logon, Authenticated Users, Users and Guests. It examines the presence of broad grants. It cannot resolve effective access through deny entries, group nesting, file permissions or network controls. A local share is not proof of public access. No network hosts, external addresses, websites, personal files or profiles are searched. Existing active connections, user identity, share names and access-list contents are not exported.

For a third-party antivirus or firewall, confirm coverage using the provider's own dashboard. On managed PCs, consult the administrator before changing policies. Windows Update history includes retries. A successful retry can follow an earlier failure. No online search for missing patches takes place.

The system reads fixed Windows settings with an embedded, non-interactive PowerShell command. It does not request elevation, bypass execution policy, schedule scans, read browser history or alter configuration. Only a named set of bounded integer values crosses into the evaluator. Missing, unsupported or denied checks yield manual guidance. A time limit of 75 seconds prevents indefinite collection. If interrupted, previously completed groups can still be included. If no usable readings are returned, the report shows all checks as Unknown.

The app does not claim malware detection, proof of public exposure, legal compliance or security certification. Status changes compare the immediately preceding run in the same interactive session. They are observations, not proof of who changed a setting.

## Microsoft documentation

- [Windows Firewall profiles and effective policy](https://learn.microsoft.com/en-us/powershell/module/netsecurity/get-netfirewallprofile)
- [Connection profiles](https://learn.microsoft.com/en-us/powershell/module/netconnection/get-netconnectionprofile)
- [Microsoft Defender status](https://learn.microsoft.com/en-us/powershell/module/defender/get-mpcomputerstatus)
- [Windows Security providers](https://support.microsoft.com/en-us/windows/security/windows-security/windows-security-app-settings)
- [User Account Control configuration](https://learn.microsoft.com/en-us/windows/security/application-security/application-control/user-account-control/settings-and-configuration)
- [Windows Update restart status](https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-isysteminformation-get_rebootrequired)
- [Windows Update local history](https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iupdatesearcher-queryhistory) and [operation result codes](https://learn.microsoft.com/en-us/windows/win32/api/wuapi/ne-wuapi-operationresultcode)
- [SMB shares](https://learn.microsoft.com/en-us/powershell/module/smbshare/get-smbshare), [share access lists](https://learn.microsoft.com/en-us/powershell/module/smbshare/get-smbshareaccess) and [SMB versions](https://learn.microsoft.com/en-us/windows-server/storage/file-server/troubleshoot/detect-enable-and-disable-smbv1-v2-v3)
