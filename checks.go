package main

import (
	"fmt"
	"sort"
	"time"
)

const (
	priority = "Action"
	review   = "Review"
	unknown  = "Unknown"
	clear    = "Passed"
	version  = "1.1.0-preview.1"
)

var ranks = map[string]int{priority: 0, review: 1, unknown: 2, clear: 3}

type Finding struct {
	ID, Category, Title, Status                      string
	Evidence, Meaning, Setting, Next, Verify, Source string
	Previous                                         string
}
type Report struct {
	Version, Generated string
	Example, Partial   bool
	Coverage           int
	Counts             map[string]int
	Checks             []Finding
	PreviousRun        string
	Changes            int
}

func (c Finding) Changed() bool       { return c.Previous != "" && c.Status != c.Previous }
func (c *Finding) result(s, e string) { c.Status = s; c.Evidence = e }
func assessment(f Facts, now time.Time, demo, partial bool, previous *Report) Report {
	r := Report{Version: version, Generated: now.UTC().Format(time.RFC3339), Example: demo, Partial: partial, Counts: map[string]int{priority: 0, review: 0, clear: 0, unknown: 0}}
	r.Checks = append(r.Checks, network(f)...)
	r.Checks = append(r.Checks, protection(f)...)
	r.Checks = append(r.Checks, updates(f)...)
	r.Checks = append(r.Checks, sharing(f)...)
	before := map[string]string{}
	if previous != nil && previous.Example == demo && previous.Version == version {
		r.PreviousRun = previous.Generated
		for _, item := range previous.Checks {
			before[item.ID] = item.Status
		}
	}
	for i := range r.Checks {
		item := &r.Checks[i]
		item.Previous = before[item.ID]
		if item.Changed() {
			r.Changes++
		}
		r.Counts[item.Status]++
		if item.Status != unknown {
			r.Coverage++
		}
	}
	sort.SliceStable(r.Checks, func(i, j int) bool { return ranks[r.Checks[i].Status] < ranks[r.Checks[j].Status] })
	return r
}

func network(f Facts) []Finding {
	var out []Finding
	for _, p := range []string{"Public", "Private", "Domain"} {
		key := "fw" + p
		item := Finding{ID: "FW-" + p, Category: "Network", Title: p + " firewall", Source: "Windows Firewall · ActiveStore",
			Meaning: "This measures Microsoft’s firewall profile even when that network type is inactive. A separate firewall may provide protection.",
			Setting: "Windows Security → Firewall & network protection → " + p + " network",
			Next:    "Check your firewall provider. If Windows protects this profile, turn on Microsoft Defender Firewall. Leave managed settings to your administrator.",
			Verify:  "Confirm this profile shows On, then run another check. If you use a separate provider, verify its protection directly."}
		if !f.has(key) {
			item.result(unknown, "Windows did not return an effective on/off setting for this profile.")
		} else if f.bit(key) {
			item.result(clear, "Microsoft Defender Firewall is on for the "+p+" profile.")
			item.Next = "Keep the profile enabled. Review individual app exceptions if connectivity changes."
		} else {
			status := review
			if f["net"+p] > 0 {
				status = priority
			}
			item.result(status, "Microsoft Defender Firewall is off for the "+p+" profile.")
			if status == priority {
				item.Evidence += " A connection currently uses this profile."
			}
		}
		out = append(out, item)
	}
	item := Finding{ID: "NET-01", Category: "Network", Title: "Network trust", Source: "Windows connection profiles",
		Meaning: "A Private profile can allow network discovery and sharing. Only you can decide whether the network is trustworthy.",
		Setting: "Settings → Network & internet → Wi-Fi or Ethernet → Connected network",
		Next:    "Use Public on shared or unfamiliar networks. Use Private on trusted networks when local discovery or sharing is needed. Leave domain profiles to your administrator.",
		Verify:  "Check the category of each active connection. A trusted Private network can remain a review item."}
	if !f.has("netPublic", "netPrivate", "netDomain") || f["netPublic"]+f["netPrivate"]+f["netDomain"] == 0 {
		item.result(unknown, "No readable connection profile. This PC may be offline.")
	} else {
		status := clear
		if f["netPrivate"] > 0 {
			status = review
		}
		item.result(status, fmt.Sprintf("Connection profiles — %d public, %d private and %d domain.", f["netPublic"], f["netPrivate"], f["netDomain"]))
	}
	return append(out, item)
}

func protection(f Facts) []Finding {
	provider := "Windows Security → Settings → Manage providers"
	rt := Finding{ID: "AV-01", Category: "Protection", Title: "Real-time antivirus", Source: "Microsoft Defender status",
		Meaning: "This measures Defender in normal active mode. A passive or disabled Defender can accompany another antivirus.",
		Setting: provider,
		Next:    "Identify the active antivirus. For Defender, check Virus & threat protection → Manage settings → Real-time protection. Otherwise check your active provider directly.",
		Verify:  "Confirm your antivirus reports real-time protection. Another provider can leave this check unknown."}
	sig := Finding{ID: "AV-02", Category: "Protection", Title: "Antivirus definitions", Source: "Microsoft Defender signature age",
		Meaning: "Exposure Lens flags signatures older than three days for review. This local threshold alone cannot establish whether the PC is protected.",
		Setting: "Windows Security → Virus & threat protection → Protection updates",
		Next:    "Check for protection updates using your active antivirus. If updates fail repeatedly, review the error with the provider.",
		Verify:  "Confirm a successful update and a recent protection date, then recheck."}
	if !f.bit("defenderNormal") || !f.bit("avEnabled") {
		msg := "Active Defender status was unavailable. Check your antivirus provider."
		if f.has("defenderNormal") && !f.bit("defenderNormal") {
			msg = "Defender is outside normal active mode. Check the current provider."
		}
		rt.result(unknown, msg)
		sig.result(unknown, "The app could not verify the active antivirus definitions.")
		sig.Setting = provider
	} else {
		switch {
		case !f.has("realTime"):
			rt.result(unknown, "Defender did not report the real-time setting.")
		case f.bit("realTime"):
			rt.result(clear, "Defender reports real-time protection is on.")
			rt.Next = "Keep real-time protection enabled and review Windows Security alerts."
		default:
			rt.result(priority, "Defender is active but reports real-time protection is off.")
		}
		switch {
		case f.bit("signatureStale"):
			sig.result(priority, "Defender flags its security intelligence as out of date.")
		case !f.has("signatureAge"):
			sig.result(unknown, "No usable signature age was reported.")
		default:
			s := clear
			if f["signatureAge"] > 3 {
				s = review
			}
			sig.result(s, fmt.Sprintf("Reported signature age in days — %d.", f["signatureAge"]))
			if s == clear {
				sig.Next = "Keep automatic security intelligence updates enabled."
			}
		}
	}
	ac := Finding{ID: "AC-01", Category: "Protection", Title: "Administrator prompts", Source: "Windows UAC policy",
		Meaning: "The User Account Control master switch and administrator prompt policy help you review changes that require elevated privileges.",
		Setting: "Start → Change User Account Control settings",
		Next:    "Review the notification level. Use the Windows default or a stricter level. For a disabled or managed master policy, ask a trusted administrator to check the policy.",
		Verify:  "After any required restart, run the check again. Both UAC and administrator prompts should be enabled."}
	switch {
	case f.has("uac") && !f.bit("uac"):
		ac.result(priority, "The User Account Control master policy is disabled.")
	case !f.has("uac", "prompt"):
		ac.result(unknown, "Windows did not provide both account-control settings.")
	case f["prompt"] == 0:
		ac.result(priority, "Administrator elevation can proceed without a prompt.")
	default:
		ac.result(clear, "User Account Control and administrator prompts are enabled.")
		ac.Next = "Keep prompts enabled. Review the publisher before approving a change."
	}
	return []Finding{rt, sig, ac}
}
