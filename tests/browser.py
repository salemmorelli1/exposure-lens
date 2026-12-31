"""Optional Playwright verification. Run from the source root after bash build.sh."""
import base64
import json
import os
from pathlib import Path
from tempfile import TemporaryDirectory

from playwright.sync_api import sync_playwright

SOURCE = Path("cmd/pack/assets/samples.json")
HTML = Path("build/Exposure-Lens-Metadata.html")
samples = json.loads(SOURCE.read_text(encoding="utf-8"))


def pick(key, name):
    return {"name": name, "mimeType": "application/octet-stream",
            "buffer": base64.b64decode(samples[key])}


def report(page, folder):
    path = Path(folder) / "export.json"
    with page.expect_download() as download:
        page.click("#export")
    download.value.save_as(path)
    return json.loads(path.read_text(encoding="utf-8"))


def check_page(page, folder):
    errors, requests = [], []
    page.on("pageerror", lambda err: errors.append(str(err)))
    page.on("console", lambda m: errors.append(m.text) if m.type == "error" else None)
    page.on("request", lambda r: requests.append(r.url) if r.url.startswith(("https:", "http:")) else None)
    page.set_default_timeout(12000)
    page.goto(HTML.resolve().as_uri())
    page.click("#help")
    page.click("#dismiss")

    def widths():
        for width in (320, 360, 390, 520, 690, 820, 821, 920, 1024, 1366, 1920):
            page.set_viewport_size({"width": width, "height": 880})
            assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), width
        page.set_viewport_size({"width": 1280, "height": 880})

    widths()
    page.click("#sample")
    page.wait_for_selector("#compare")
    assert page.locator(".file").count() == 4
    assert "5 metadata flags" in page.inner_text("#detail")
    page.click("#compare")
    page.wait_for_selector(".compare")
    assert "No longer detected" in page.inner_text(".compare")
    assert report(page, folder)["synthetic"] is True
    widths()
    for button in page.locator(".file").all():
        button.click()
        assert button.get_attribute("aria-pressed") == "true"
    page.click("#clear")
    # A late read from an abandoned operation must not populate a new report.
    page.evaluate("""() => {
        document.getElementById('sample').click();
        document.getElementById('cancel').click();
    }""")
    assert page.locator("#start").is_visible()
    assert "canceled" in page.inner_text("#notice")
    secret = "PRIVATE-CANARY-" + "a"*118 + "<svg>.dat"
    files = [pick("Example photo.jpg", secret),
             pick("Example draft.docx", "PRIVATE-CANARY.docx"),
             {"name": "PRIVATE-CANARY.jpg", "mimeType": "image/jpeg",
              "buffer": b"unsupported PRIVATE-CANARY"}]
    page.set_input_files("#files", files)
    page.wait_for_selector("#compare")
    assert page.locator(".file").count() == 3
    assert "PRIVATE-CANARY" not in page.inner_text("#review")
    page.check("#names")
    assert secret in page.inner_text("#list")
    assert page.locator("#list .fileText svg").count() == 0
    widths()
    page.set_input_files("#copy", pick("Example brief.pdf", "PRIVATE-CANARY.pdf"))
    page.wait_for_selector(".compare")
    assert "cannot be compared" in page.inner_text(".compare")
    assert "No longer detected" not in page.inner_text(".compare")
    page.set_input_files("#copy", pick("Example revision.jpg", "PRIVATE-CANARY.jpg"))
    page.wait_for_selector("#working", state="hidden")
    result = report(page, folder)
    assert "No longer detected" in page.inner_text(".compare")
    assert not result["synthetic"]
    assert result["files"][0]["copy"]["fields"] == []
    assert result["files"][2]["coverage"] == "unavailable"
    assert not any(s in json.dumps(result) for s in ("PRIVATE-CANARY", "Fictional owner", "EXAMPLE"))
    page.evaluate("window.dispatchEvent(new Event('beforeprint'))")
    page.emulate_media(media="print")
    assert page.locator("#paper article:visible").count() == 3
    assert "PRIVATE-CANARY" not in page.inner_text("body")
    page.emulate_media(media="screen")
    page.click("#clear")
    assert "PRIVATE-CANARY" not in page.text_content("body")
    assert not page.locator("#names").is_checked()
    page.set_input_files("#files", [files[0]] * 21)
    assert "20 files" in page.inner_text("#notice")
    assert page.locator("#start").is_visible()
    assert not errors and not requests, (errors, requests)
    print("Passed responsive layouts, samples, cancellation, file selection, copy comparison,")
    print("redacted print/JSON, limits and clearing. Zero HTTP requests and browser errors.")


if __name__ == "__main__":
    with sync_playwright() as pw, TemporaryDirectory() as folder:
        browser = pw.chromium.launch(executable_path=os.getenv("CHROMIUM_BIN"))
        check_page(browser.new_page(), folder)
        browser.close()
