# Exposure Lens

[![Windows and Linux checks](https://github.com/salemmorelli1/exposure-lens/actions/workflows/check.yml/badge.svg?branch=main)](https://github.com/salemmorelli1/exposure-lens/actions/workflows/check.yml)

## Phase 2 preview · File privacy review

Before sharing a photo or document, identify metadata that could expose a location, an author or a device. Compare the original with a revised copy, then export a report that omits names, paths and actual metadata values.

**[Walkthrough and supported checks](docs/METADATA.md)** · [Stable Phase 1 release](https://github.com/salemmorelli1/exposure-lens/releases/tag/v1.0.0)

![Offline metadata inspector showing four fictional files](docs/metadata-preview.png)

### Try the preview

- In the preview ZIP, open **Exposure-Lens-Metadata.html** in a local browser, or launch **ExposureLens.exe**, type **M** and press Enter. Choose **Try a sample**, then **Try a revised copy**.
- From this source tree, run `bash build.sh` using Go 1.26.6 and open `build/Exposure-Lens-Metadata.html`. The Windows application is in the same build folder.
- Live inspection requires an explicit selection. The tool checks common photo and Office formats and flags a limited set of plain-text PDF markers. It leaves files unchanged. A result with no flags cannot rule out other disclosures.

[The shared Go parser](internal/metadata) runs both natively and as WebAssembly in a browser worker. It uses only standard library packages. The browser UI, runtime and examples ship in a single offline file. The [test workflow](.github/workflows/check.yml) exercises the new parser and the original Windows review with synthetic data.

## Phase 1 · Windows diagnostics

**[Try the Phase 1 example](https://salemmorelli1.github.io/exposure-lens/)** · **[Download v1.0.0 for Windows 11 x64](https://github.com/salemmorelli1/exposure-lens/releases/download/v1.0.0/Exposure-Lens-Windows-x64.zip)** · [Release and checksums](https://github.com/salemmorelli1/exposure-lens/releases/tag/v1.0.0)

Exposure Lens gives a Windows user a local answer to three questions. Which security settings need attention? Where can I check them? How do I confirm a fix?

Phase 1 runs **13 read-only checks** covering firewall profiles, network trust, Microsoft Defender, User Account Control, recent update history and SMB file sharing. A Go application turns readings from Windows PowerShell into offline HTML and JSON reports. The user decides which settings to change.

**Try it in 30 seconds.** In the fictional example, choose **Action needed** and open **Public firewall**. The active network category explains the priority. Then choose **Unknown** to see what happens when share permissions cannot be read. The browser demo uses synthetic data and cannot inspect your computer.

![Synthetic sample of the local dashboard](docs/example.png)

### Run the original Windows package

Download the Windows ZIP above and use **Extract All**. Open the extracted **Exposure-Lens** folder. Open **ExposureLens.exe** and press **Enter** to review the current PC. Start as a normal user. The program uses the built-in Windows PowerShell host. It has no Python, Node, web server or third-party application dependency. The target is Windows 11 x64.

The report opens in your default browser. Keep the console open if you want to compare your next assessment. The included **Example-Report.html** is fictional. Opening a report or refreshing it never starts a scan.

| Console input | Effect |
| --- | --- |
| Enter at startup | Inspect the current PC and open the report |
| D at startup | Run the synthetic case without inspecting security settings |
| R then Enter | Recheck in this session, keeping prior output and showing status changes |
| O then Enter | Open the report again |
| F then Enter | Show the new report folder |
| Q then Enter | Close the app |

From Git Bash in the extracted release directory, verify the package and run it interactively.

```bash
sha256sum -c SHA256SUMS.txt && ./ExposureLens.exe
```

For a single assessment without automatically launching a browser, run `./ExposureLens.exe check`. To generate only simulated data, run `./ExposureLens.exe demo`. Result code 0 means a report was written and some readings were available. It does not mean every check passed. Code 2 indicates invalid input, a storage failure, an unsupported platform or zero usable readings. In that last case, look for an all-unknown report with manual checks.

The Windows build is unsigned. Keep your Windows security protections in place. Use only on an authorized PC. If policy blocks the app, respect that policy. You can inspect all the source code and build it yourself in an approved development environment.

## Read the results

| Status | How to respond |
| --- | --- |
| Action | Check an observed setting promptly. Verify which protection provider or policy applies before making changes. |
| Review | Decide whether this fits your situation. A deliberately shared folder can be appropriate. |
| Unknown | The tool lacked usable information. Follow the manual instructions in the report. |
| Passed | This specific check met its rule at the time of collection. |

The ring counts checks by status. A pass applies only to the individual rule. Open an item for the observation, source and recommended steps. The category dropdown works within the selected status. Printing includes all checks, even when filters are active.

## Storage and privacy

Press **Windows+R** and enter `%LOCALAPPDATA%\ExposureLens\Reports`. Each run creates a separate folder with a timestamp in UTC and a random suffix. Example runs use `%LOCALAPPDATA%\ExposureLens\Examples`. Nothing is saved to the repository. The report times in the HTML adapt to the viewer’s time zone.

- **report.html** is a standalone interactive snapshot with all assets embedded.
- **report.json** contains the same findings and summary in a machine-readable format.
- **SHA256SUMS.txt** lists digests for those two files. Keep a copy separately if using it for later comparison.

Only check results, status changes, counts, times and fixed explanatory text enter the report. It contains no machine name, Wi-Fi name, IP address, account name, arbitrary share name or directory path from the PC. The fixed SalemDrop check records whether that specifically named share exists.

Files are unencrypted and inherit access controls from the user’s local profile. Administrators, backup systems and anyone with access to that profile may be able to read them. A browser may remember the local file path. Do not post live reports or screenshots publicly. Delete unwanted report folders through File Explorer when finished. The app has no upload, analytics or background service.

## How the assessment works

| Step | Design choice | Where to inspect it |
| --- | --- | --- |
| Collect | Windows PowerShell emits small groups of numeric readings. A provider failure leaves other groups usable. | [Collector](collect.ps1) |
| Validate | The Go decoder checks field names, bounds, duplicates and output size before passing readings to the rules. | [Input validation](collect.go) |
| Decide | Each finding records the observation, its source, a next step and how to recheck. Missing evidence stays visible. | [Network and protection](checks.go) · [Updates and sharing](checks_more.go) |
| Report | Render a self-contained HTML report and JSON with a SHA-256 manifest in a new local folder. | [Report writer](report.go) · [Privacy tests](report_test.go) |

A local finding cannot establish whether an outsider can reach the PC. Phase 1 performs no remote probes, malware scanning or online patch search. [Check definitions and limitations](docs/CHECKS.md) documents each rule, including the optional SalemDrop exchange check.

## Reproduce Phase 1

To run the tests against the published milestone in Git Bash with Go installed, use a fresh folder.

```bash
git clone --branch v1.0.0 --depth 1 https://github.com/salemmorelli1/exposure-lens.git
cd exposure-lens
go test -count=1 ./...
go vet ./...
go run . demo
```

The demo should produce **1 Action, 3 Review, 1 Unknown and 8 Passed**. The Windows test substitutes simulated PowerShell providers. Linux supports the tests, demo and Windows cross-build. Live collection requires Windows.

## Build the original Windows executable

The source uses the Go standard library. It embeds the collector and static report assets. In the v1.0.0 source folder from the previous step, run the following with Go 1.26.6 and Git Bash to reproduce the supplied x64 build.

```bash
bash build.sh
```

The resulting executable and a new checksum list are under `build/`. The build uses no external Go modules. You can also run `go test -count=1 ./...` and `go vet ./...`. Windows runs an extra integration test with simulated providers in Windows PowerShell. The included GitHub Actions workflow uses synthetic data on Linux and Windows. It never requests a live system report.

### Release integrity

The original v1.0.0 ZIP contains its matching source, a fictional report and an internal checksum manifest. To check the download first, save [SHA256SUMS.txt](https://github.com/salemmorelli1/exposure-lens/releases/download/v1.0.0/SHA256SUMS.txt) and the ZIP in the same folder. From Git Bash in that folder run `sha256sum -c SHA256SUMS.txt`. Stop if verification fails.

After extraction, you can compare the executable with a separate build from this tag. The SHA-256 digest for the v1.0.0 Windows x64 executable is `48a014a0662c8cded178c0bede72fb62e7d6b7ac52c745033c9c7f07bee517fd`.

The [Go license](docs/GO-LICENSE.txt) covers the Go runtime and standard library in the compiled application.
