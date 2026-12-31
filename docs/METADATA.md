# File privacy review

The Phase 2 preview adds an opt-in review of file metadata to Exposure Lens. It is separate from the 13 Windows checks. A PC assessment never opens user documents.

## A one-minute walkthrough

1. Open **Exposure-Lens-Metadata.html** from the extracted preview with Edge or Chrome. Alternatively, start the preview **ExposureLens.exe**, enter **M** and press Enter.
2. Select **Try a sample**. The four fictional files go through the actual parser. The JPEG has five flags. Its location, identifier and author fields merit attention before sharing.
3. Choose **Try a revised copy**. The same photograph has been exported without those fields. The tool will describe which categories it no longer detects.
4. Select the Word example for revision history, the PDF to see a limited result, or the PNG for an example without selected indicators.
5. Choose **Clear** before starting a personal review. Choose local files or drop them onto the opening panel. Use **Show names** only when needed.
6. Make any changes in a separate copy with the application that created it. Choose **Check a copy** on the matching original. The tool compares field categories. It cannot establish that two files show the same subject or that every private detail is gone.

The app never edits the original. Review the filename, visible text, photos, reflections, screenshots and attachments yourself. Only inspect files you own or have permission to review.

## Interpret the results

| Label | What the reader observed | Next step |
| --- | --- | --- |
| Priority | A location, identity or unique identifier field | Decide whether to disclose it and check a separate copy. |
| Review | Other metadata, history or container markers | Review comments, properties and related content. |
| None flagged | The supported checks found no selected indicators | Inspect the actual content and any unsupported fields separately. |
| Limited | Only some checks were possible | Read any flags and follow up manually. |
| Unavailable | The selected format, limits or permissions prevented inspection | Use an authorized local copy and its original application. |

A field can be empty or inaccurate. For example, an EXIF GPS directory can include non-coordinate tags. Only the category is reported. Priority is a review order, never a risk probability. A limited inspection stays marked Limited even if high-priority fields are present.

## Scope and limits

| Input | Selected checks | Boundaries |
| --- | --- | --- |
| JPEG, PNG and WebP | EXIF GPS, camera, owner, time, device IDs, previews, XMP and selected text or editorial markers | JPEG metadata before the first scan only. No pixel inspection, proprietary maker-note decoding or full IPTC extraction. Compressed PNG text can yield a limited review. |
| HEIC / HEIF | Primary metadata box, Exif and RDF XML items using file offsets or inline data | Common still-image layouts. Unsupported item layouts or incomplete structures need manual review. No video analysis. |
| Word, Excel and PowerPoint | Standard OOXML properties, part names for comments, embedded media and notes, selected revision markers and hidden workbook sheets | Checks conventional DOCX, XLSX and PPTX paths. No embedded-file recursion. Hidden rows, sidecars, slide content, macros and revision histories in online services are outside scope. Legacy and encrypted Office binaries require separate review. |
| PDF | Plain-text dictionary-key hints for authors, software, dates, descriptions, metadata, annotations and attachments | Always limited. Keys can refer to older revisions or appear in ordinary content. Encoded names and compressed objects can be missed. An encryption marker stops the check. |

The reader uses signatures and bounded container checks. It cannot certify a file's validity, safety or suitability for release. It never executes embedded content or contacts a linked resource. This tool is for reviewing your own ordinary exports, not opening suspicious attachments.

Choose up to 20 files per selection, 32 MiB per file and 128 MiB per selection. The browser processes files sequentially in a disposable worker. It stops an unresponsive inspection after 15 seconds. Office processing limits include 4,096 members, a 2 MiB central directory and 8 MiB of selected uncompressed XML in total. No archive member is extracted to disk.

## Privacy model

- The HTML bundles the Go WebAssembly parser, runtime, sample data and interface. No server, analytics or network request is required. It reads selected file bytes in memory, including file content needed to locate metadata. The worker receives bytes without filenames. Only fixed field codes, format and coverage indicators return to the page.
- The Windows **M** option writes a copy of the bundled page to a new `%LOCALAPPDATA%\ExposureLens\Inspector-*` folder and opens it. This file contains the inspector and fictional examples. Session findings stay in memory unless exported or printed.
- **Clear** discards the app's results and terminates any active worker. It cannot erase operating-system or browser records, swap memory, print history or existing exports. Use local folders to avoid cloud-provider downloads. Disable browser print headers and footers to avoid the page address.
- **Export JSON** and **Print** use numbered aliases even when names are visible. Exports are unencrypted. A list of categories may itself be sensitive. Keep reports, original files and personal screenshots out of Git and pull requests.
- Command arguments can appear in process lists or shell history. Prefer the browser picker for sensitive filenames. The native command is designed for trusted local paths, rejects direct UNC input and skips symlinks. Use the application on your own machine.

## Build and verify

In the source folder with Go 1.26.6 and Git Bash, run the commands below. No external Go modules are used. Node 22 or newer is only needed for the worker test.

```bash
bash build.sh
node tests/runtime.cjs
(cd build && sha256sum -c SHA256SUMS.txt)
```

The build compiles [the parser](../internal/metadata) for WebAssembly, assembles one HTML file and embeds that file in the Windows executable. The regular Go build without the `inspector` tag supports explicit path input, tests and Windows diagnostics. Use the build script to enable the interactive browser launcher.

The preview accepts one or more explicit files in Git Bash. Substitute your selected paths.

```bash
./build/ExposureLens.exe metadata "example.jpg" "example.docx"
```

The native command prints a JSON array in argument order. Each result has `format`, `coverage`, optional `reason` and `fields`. Code 0 means all selected checks ran, even if flags were found. Code 1 means at least one file was partial or unavailable. Code 2 indicates input, startup or output trouble.

For optional browser regression testing, use a Python environment with Playwright and Chromium installed. Run `python tests/browser.py` from the project root. To use an existing Chromium executable set `CHROMIUM_BIN`. The test verifies layout, redaction, comparison, clearing and absence of HTTP requests in the tested workflow.

## Reference material

- [Apple guidance on location metadata in Photos](https://support.apple.com/guide/personal-safety/ips0d7a5df82/web)
- [Microsoft Office Document Inspector](https://support.microsoft.com/en-us/office/collab-files/remove-hidden-data-and-personal-information-by-inspecting-documents-presentations-or-workbooks)
- [Adobe guidance on hidden PDF content](https://helpx.adobe.com/acrobat/desktop/protect-documents/redact-pdfs/sanitize.html)
- [Exif tag reference](https://exiv2.org/tags.html), [PNG specification](https://www.w3.org/TR/png/) and [WebP container documentation](https://developers.google.com/speed/webp/docs/riff_container)
