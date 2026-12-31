package main

import "fmt"

func updates(f Facts) []Finding {
	pending := Finding{ID: "UP-01", Category: "Updates", Title: "Update restart", Source: "Windows Update Agent · system information",
		Meaning: "A restart may be needed to complete an installation. This check covers Windows Update requests only.",
		Setting: "Settings → Windows Update",
		Next:    "Save your work and use Windows Update to schedule a restart if one is requested.",
		Verify:  "After restarting, open Windows Update and run another assessment."}
	if !f.has("restart") {
		pending.result(unknown, "Windows Update did not report its restart state.")
	} else if f.bit("restart") {
		pending.result(review, "Windows Update reports that a restart is required.")
	} else {
		pending.result(clear, "Windows Update reports no pending restart.")
		pending.Next = "Check Windows Update periodically for available updates."
	}
	hist := Finding{ID: "UP-02", Category: "Updates", Title: "Recent update history", Source: "Windows Update Agent · local history",
		Meaning: "Checks installation attempts from the last 14 days within the latest 50 history entries. It cannot establish which updates are missing.",
		Setting: "Settings → Windows Update → Update history",
		Next:    "Compare recent errors with subsequent successful attempts. If an update is still outstanding, follow the guidance shown in Windows Update.",
		Verify:  "Confirm the latest attempt for each affected update succeeded. A previous failure can remain visible for 14 days."}
	switch {
	case !f.has("updateEvents", "updateIssues") || f["updateIssues"] > f["updateEvents"]:
		hist.result(unknown, "The local update history could not be evaluated.")
	case f["updateEvents"] == 0:
		hist.result(unknown, "No installation attempts in the inspected window. Check Windows Update manually.")
	case f["updateIssues"] > 0:
		hist.result(review, fmt.Sprintf("%d of %d recent installation attempts did not report full success.", f["updateIssues"], f["updateEvents"]))
	default:
		hist.result(clear, fmt.Sprintf("All %d inspected installation attempts reported success.", f["updateEvents"]))
		hist.Next = "Use Windows Update to check for newer updates."
	}
	return []Finding{pending, hist}
}

func sharing(f Facts) []Finding {
	const sharesUI = "Computer Management → Shared Folders → Shares"
	protocol := Finding{ID: "SMB-01", Category: "Sharing", Title: "Legacy SMB server", Source: "SMB server configuration",
		Meaning: "The SMBv1 server supports a legacy file-sharing protocol. This setting cannot establish network reachability.",
		Setting: "Start → Turn Windows features on or off → SMB 1.0/CIFS File Sharing Support",
		Next:    "Check whether older devices rely on SMBv1. If none require it, remove the SMBv1 server feature in Windows Features. Keep modern SMB available for supported devices.",
		Verify:  "After any requested restart, confirm the SMBv1 server feature is disabled and rerun the check."}
	switch {
	case !f.has("smb1"):
		protocol.result(unknown, "The legacy server setting was unavailable. This can reflect permissions.")
	case f.bit("smb1"):
		protocol.result(priority, "The Windows SMBv1 server setting is enabled.")
	default:
		protocol.result(clear, "The Windows SMBv1 server setting is off.")
		protocol.Next = "Keep the legacy server feature disabled."
	}
	inv := Finding{ID: "SMB-02", Category: "Sharing", Title: "Shared folders", Source: "Local SMB file-share inventory",
		Meaning: "Counts non-special SMB folder shares, including hidden custom shares. Configuring a share alone does not establish internet exposure.",
		Setting: sharesUI,
		Next:    "Review the owner and purpose of each custom share. Check for open transfers before stopping unused shares. Leave Windows administrative shares intact.",
		Verify:  "Confirm that only intended folders remain shared. Active shares will continue to appear for review."}
	switch {
	case !f.has("shareCount"):
		inv.result(unknown, "No usable file-share inventory was available.")
	case f["shareCount"] == 0:
		inv.result(clear, "No non-special SMB file shares were listed.")
		inv.Next = "Leave sharing off when unnecessary."
	default:
		n := f["shareCount"]
		text := fmt.Sprintf("%d custom file shares are configured.", n)
		if n == 1 {
			text = "One custom file share is configured."
		}
		if f["netPublic"] > 0 {
			text += " A public network profile is also active."
		}
		inv.result(review, text)
	}
	grants := Finding{ID: "SMB-03", Category: "Sharing", Title: "Broad share permissions", Source: "SMB share-level access lists",
		Meaning: "Looks for allow entries for Everyone, Guests, Users, Authenticated Users and Anonymous Logon. Deny rules, group membership, NTFS permissions and firewall policy also affect actual access.",
		Setting: sharesUI + " → Share properties → Share Permissions",
		Next:    "Review wide grants with the folder owner. Limit writing to the intended accounts and check the folder’s Security tab as well.",
		Verify:  "Verify effective permissions, then rerun. A broad allow entry remains flagged even if another rule limits access."}
	switch {
	case !f.has("shareCount"):
		grants.result(unknown, "No reliable inventory was available to check permissions.")
	case f["shareCount"] == 0:
		grants.result(clear, "There are no custom file shares to check.")
		grants.Next = "If you create a share, grant access only to intended accounts."
	case f["shareCount"] > 64:
		grants.result(unknown, "More than 64 custom shares. Automatic permission review was skipped.")
	case !f.has("broadRead", "broadWrite") || f["broadRead"]+f["broadWrite"] > f["shareCount"]:
		grants.result(unknown, "The app could not verify every share access list. Review permissions locally.")
	case f["broadWrite"] > 0:
		grants.result(priority, fmt.Sprintf("Shares with a broad Change or Full allow entry — %d.", f["broadWrite"]))
	case f["broadRead"] > 0:
		grants.result(review, fmt.Sprintf("Shares with a broad Read allow entry — %d.", f["broadRead"]))
	default:
		grants.result(clear, "No broad allow entry from the checked groups was found.")
		grants.Next = "Review access lists again when users or shares change."
	}
	drop := Finding{ID: "SMB-04", Category: "Sharing", Title: "SalemDrop exchange", Source: "Local share and SMB encryption settings",
		Meaning: "This checks the share named SalemDrop and the server’s encryption policy. It does not test a connection to a phone.",
		Setting: sharesUI + " → SalemDrop",
		Next:    "If transfers are finished, confirm no files are open and stop sharing that folder. Otherwise verify the intended accounts, encryption requirement and trusted network.",
		Verify:  "When finished, rerun to confirm the share is absent. An intentional encrypted share remains a review item."}
	switch {
	case !f.has("dropCount"):
		drop.result(unknown, "The app could not determine whether the exchange share exists.")
	case f["dropCount"] == 0:
		drop.result(clear, "No SalemDrop share was listed.")
		drop.Next = "Keep a temporary exchange open only while you need it."
	case f["dropCount"] > 1:
		drop.result(review, "Multiple matching shares were returned. Review each scope individually.")
	case f.has("encryptionRequired") && !f.bit("encryptionRequired"):
		drop.result(priority, "The exchange exists and server policy does not reject unencrypted clients.")
	case f.has("dropEncrypted", "encryptAll") && !f.bit("dropEncrypted") && !f.bit("encryptAll"):
		drop.result(priority, "Neither the exchange share nor the whole server requests SMB encryption.")
	case f.bit("encryptionRequired") && (f.bit("dropEncrypted") || f.bit("encryptAll")):
		drop.result(review, "The share exists with encryption required. Confirm you still need it.")
	default:
		drop.result(unknown, "The share exists. Its encryption requirement could not be verified.")
	}
	return []Finding{protocol, inv, grants, drop}
}
