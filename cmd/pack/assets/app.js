(() => {
  "use strict";
  const $ = (id) => document.getElementById(id);
  const put = (parent, tag, text, cls = "") => {
    const el = document.createElement(tag);
    if (text !== undefined) el.textContent = text;
    if (cls) el.className = cls;
    parent.append(el);
    return el;
  };
  function icon(parent, key) {
    const ns = "http://www.w3.org/2000/svg";
    const svg = document.createElementNS(ns, "svg"),
      use = document.createElementNS(ns, "use");
    svg.setAttribute("aria-hidden", "true");
    use.setAttribute("href", "#" + key);
    svg.append(use);
    parent.append(svg);
  }
  function tile(parent, key, style = "") {
    icon(put(parent, "span", undefined, "tile " + style), key);
  }
  const labels = {
    location: [
      "Location tags",
      "GPS or place fields can disclose where a photo was taken.",
      "attention",
    ],
    identifier: [
      "Unique identifiers",
      "Device serial numbers or document IDs can connect separate files.",
      "attention",
    ],
    identity: [
      "Author or organization",
      "Creator, last editor, ownership or company fields can identify people.",
      "attention",
    ],
    annotations: [
      "Comments, notes or annotations",
      "Review discussions, slide notes and annotation markers before sharing.",
      "review",
    ],
    edits: [
      "Editing history",
      "Change records can preserve old text or reviewer details.",
      "review",
    ],
    hidden: [
      "Hidden content indicators",
      "Hidden sheets or formatting may conceal content in the usual view.",
      "review",
    ],
    embedded: [
      "Attachments or links",
      "Check for embedded objects, external links and active content.",
      "review",
    ],
    device: [
      "Camera or lens",
      "Equipment tags can indicate a make or model.",
      "review",
    ],
    dates: [
      "Dates and times",
      "Capture or editing times may reveal a schedule.",
      "review",
    ],
    text: [
      "Descriptive text",
      "A title, comment, keywords or other descriptive text may travel with the file.",
      "review",
    ],
    maker: [
      "Manufacturer notes",
      "Proprietary camera data may include additional identifiers.",
      "review",
    ],
    media: [
      "Embedded media",
      "Images inside the document may carry their own metadata. Inspect them separately.",
      "review",
    ],
    preview: [
      "Embedded preview",
      "A thumbnail may still show a prior version of the content.",
      "review",
    ],
    custom: [
      "Custom properties",
      "Extra properties or XML parts may include internal references.",
      "review",
    ],
    software: [
      "Software details",
      "An application or producer field may identify the tools used.",
      "review",
    ],
    xmp: [
      "Metadata packet",
      "An XMP packet or marker may contain extra descriptive fields.",
      "review",
    ],
    iptc: [
      "Editorial metadata",
      "A resource block may include credits, captions or places.",
      "review",
    ],
  };
  const reason = {
    invalid:
      "Some file structures look incomplete or inconsistent. Check a fresh export in its original app.",
    archive:
      "This archive is damaged, protected or outside the supported Office limits.",
    protected:
      "Protection indicators were found. Review properties in an authorized copy in the original app.",
    pdf: "PDF coverage is limited to visible key names. Matches can be misleading. Compressed and protected data may be missed.",
    additional:
      "Some metadata blocks could not be interpreted. Check properties in the original app.",
    limit:
      "A size or processing limit was reached. Try a smaller copy or inspect in the original app.",
    unreadable:
      "The file could not be read. Choose an available local copy and try again.",
    legacy:
      "This file uses a legacy or protected container. Use the original app to review it.",
    empty: "The selected file is empty. Choose a complete file.",
    unsupported:
      "This format is outside the supported checks. Review it in its original app.",
    timeout: "The time limit expired. Try a smaller copy.",
    worker:
      "Your browser could not run the local inspector. Open the extracted HTML in a current Edge or Chrome browser.",
  };
  const byOrder = (fields) =>
    Object.keys(labels).filter((k) => fields.includes(k));
  const namesOf = (fields) =>
    byOrder(fields)
      .map((k) => labels[k][0])
      .join(", ");
  const isPhoto = (r) => ["JPEG", "PNG", "WebP", "HEIF"].includes(r.format);
  const isOffice = (r) => ["Word", "Excel", "PowerPoint"].includes(r.format);
  const glyph = (r) =>
    isPhoto(r) ? "gallery" : isOffice(r) ? "layers" : "doc";
  const caption = (r) => (r.format === "HEIF" ? "HEIC / HEIF" : r.format);
  function advice(r) {
    if (r.coverage === "unavailable")
      return "Open a trusted copy in the app that created it and review the file properties manually.";
    if (isPhoto(r))
      return "Export a separate copy with metadata excluded. On iPhone, open Photos → Share → Options and turn off Location for that share. Review the other fields separately.";
    if (isOffice(r))
      return "In desktop Office for Windows, save a copy. Choose File → Info → Check for Issues → Inspect Document. Review the findings before removing anything, then save and reopen the copy.";
    return "Review Document Properties. In Acrobat Pro, use Sanitize document on a copy and review hidden information before saving. Check a revised PDF manually as well.";
  }
  function classify(r) {
    if (r.coverage === "unavailable") return ["Unavailable", "unavailable"];
    if (r.coverage === "partial") return ["Limited", "partial"];
    if (r.fields.some((f) => labels[f][2] === "attention"))
      return ["Priority", "attention"];
    return r.fields.length
      ? ["Review", "review"]
      : ["None flagged", "screened"];
  }
  function badge(parent, r) {
    const [text, style] = classify(r);
    put(parent, "span", text, "badge " + style);
  }

  let rows = [],
    selected = 0,
    example = false,
    active = null,
    sequence = 0,
    abort = null;
  const exampleFiles = JSON.parse($("examples").textContent);
  const makeFile = (name) =>
    new File(
      [Uint8Array.from(atob(exampleFiles[name]), (x) => x.charCodeAt(0))],
      name,
    );
  const sampleCopy = "Example revision.jpg";
  const alias = (i) => "File " + String(i + 1).padStart(2, "0");
  const unavailable = (why) => ({
    format: "Unknown",
    coverage: "unavailable",
    reason: why,
    fields: [],
  });
  function notice(message = "") {
    $("notice").hidden = !message;
    $("notice").textContent = message;
  }
  function busy(loading) {
    $("working").hidden = !loading;
    $("start").hidden = loading || rows.length > 0;
    $("review").hidden = loading || !rows.length;
    $("actions").hidden = loading || !rows.length;
  }
  function dispose() {
    if (active) active.terminate();
    active = null;
  }
  function message(payload) {
    return new Promise((resolve, reject) => {
      let finished = false;
      const timer = setTimeout(() => finish(null, "timeout"), 15000);
      const finish = (value, why) => {
        if (finished) return;
        finished = true;
        clearTimeout(timer);
        abort = null;
        if (why) reject(new Error(why));
        else resolve(value);
      };
      abort = () => finish(null, "cancelled");
      active.onerror = (e) => {
        e.preventDefault();
        finish(null, "worker");
      };
      active.onmessage = (event) =>
        event.data === "failed" ? finish(null, "worker") : finish(event.data);
      try {
        active.postMessage(
          payload,
          typeof payload === "string" ? [] : [payload],
        );
      } catch {
        finish(null, "worker");
      }
    });
  }
  async function begin() {
    const url = URL.createObjectURL(
      new Blob([$("worker").textContent], { type: "text/javascript" }),
    );
    try {
      active = new Worker(url);
    } finally {
      URL.revokeObjectURL(url);
    }
    if ((await message($("module").textContent)) !== "ready")
      throw new Error("worker");
  }
  const read = async (file, ticket) => {
    if (file.size > 32 * 1024 * 1024) return unavailable("limit");
    if (!file.size) return unavailable("empty");
    let data;
    try {
      data = await file.arrayBuffer();
    } catch {
      return unavailable("unreadable");
    }
    if (ticket !== sequence) throw new Error("cancelled");
    return await message(data);
  };
  function stop() {
    sequence++;
    if (abort) abort();
    dispose();
    busy(false);
  }
  async function inspect(files, demo = false, pair = false) {
    if (!files.length || !$("working").hidden) return;
    notice();
    if (
      files.length > 20 ||
      files.reduce((a, f) => a + f.size, 0) > 128 * 1024 * 1024
    ) {
      notice(
        "Choose up to 20 files with a combined size of 128 MiB or less. This selection was skipped.",
      );
      return;
    }
    const ticket = ++sequence;
    const pos = selected;
    if (!pair) {
      rows = [];
      example = demo;
      selected = 0;
      $("names").checked = false;
      resetViews();
    }
    $("progress").textContent = "Starting the offline inspector…";
    $("bar").max = files.length;
    $("bar").value = 0;
    busy(true);
    try {
      try {
        await begin();
      } catch {
        if (ticket === sequence) notice(reason.worker);
        return;
      }
      const done = [];
      for (const [i, f] of files.entries()) {
        if (ticket !== sequence) return;
        $("progress").textContent = pair
          ? "Checking your copy…"
          : `Checking file ${i + 1} of ${files.length}…`;
        let result;
        try {
          if (!active) await begin();
          if (ticket !== sequence) return;
          result = await read(f, ticket);
        } catch (e) {
          if (ticket !== sequence) return;
          dispose();
          result = unavailable(e.message === "timeout" ? "timeout" : "worker");
        }
        if (ticket !== sequence) return;
        done.push({ name: f.name, result });
        $("bar").value = i + 1;
      }
      if (pair) rows[pos].copy = done[0];
      else rows = done;
    } finally {
      if (ticket === sequence) {
        dispose();
        busy(false);
        render();
        if (rows.length) {
          const target = pair
            ? document.querySelector(".compare")
            : $("summary");
          if (target) {
            target.tabIndex = -1;
            target.focus({ preventScroll: true });
            target.scrollIntoView({ block: "nearest" });
          }
        }
      }
    }
  }
  function resetViews() {
    for (const id of ["list", "detail", "paper", "summary"])
      $(id).replaceChildren();
  }
  function clear() {
    stop();
    rows = [];
    selected = 0;
    example = false;
    $("files").value = "";
    $("copy").value = "";
    $("names").checked = false;
    resetViews();
    notice();
    busy(false);
    render();
  }
  function metric(n, title, key, style) {
    const cell = put($("summary"), "div");
    tile(cell, key, style);
    const text = put(cell, "div");
    put(text, "b", n);
    put(text, "small", title);
  }
  function render() {
    $("mode").textContent =
      example && rows.length
        ? "Phase 02   /   Fictional example"
        : "Phase 02   /   Metadata";
    $("lead").textContent = rows.length
      ? example
        ? "These four examples run through the same inspector as your files."
        : "Review the flags below, then compare a revised copy."
      : "Find details a photo or document could reveal before you share it.";
    if (!rows.length) return;
    $("summary").replaceChildren();
    metric(rows.length, "Files selected", "folder", "");
    metric(
      rows.filter((x) => x.result.fields.length).length,
      "With flags",
      "eye",
      "amber",
    );
    metric(
      rows.filter((x) => x.result.coverage !== "screened").length,
      "Incomplete",
      "info",
      "violet",
    );
    metric(rows.filter((x) => x.copy).length, "Copies checked", "cycle", "");
    $("list").replaceChildren();
    rows.forEach(({ result: r, name, copy }, i) => {
      const b = put($("list"), "button", undefined, "file");
      b.setAttribute("aria-pressed", String(i === selected));
      tile(b, glyph(r), isPhoto(r) ? "" : isOffice(r) ? "violet" : "amber");
      const span = put(b, "span", undefined, "fileText");
      put(span, "b", $("names").checked ? name : alias(i)).dir = "auto";
      put(
        span,
        "small",
        caption(r) +
          " · " +
          r.fields.length +
          " flag" +
          (r.fields.length === 1 ? "" : "s") +
          (copy ? " · Compared" : ""),
      );
      badge(b, r);
      b.onclick = () => {
        selected = i;
        for (const el of $("list").children)
          el.setAttribute("aria-pressed", String(el === b));
        detail();
        if (matchMedia("(max-width:820px)").matches) {
          $("detail").scrollIntoView({ block: "start" });
          $("detail").focus({ preventScroll: true });
        }
      };
    });
    detail();
  }

  function compare(row) {
    const a = row.result,
      b = row.copy.result;
    const remaining = b.fields.filter((k) => a.fields.includes(k));
    const added = b.fields.filter((k) => !a.fields.includes(k));
    const missing = a.fields.filter((k) => !b.fields.includes(k));
    const comparable =
      a.coverage === "screened" &&
      b.coverage === "screened" &&
      a.format === b.format;
    const lines = [];
    if (!comparable)
      lines.push(
        "The format changed or a check was incomplete. Missing fields cannot be compared reliably.",
      );
    if (comparable && missing.length)
      lines.push("No longer detected in this copy — " + namesOf(missing) + ".");
    if (remaining.length)
      lines.push("Detected in both — " + namesOf(remaining) + ".");
    if (added.length)
      lines.push("Detected in the copy only — " + namesOf(added) + ".");
    if (!b.fields.length && b.coverage === "screened")
      lines.push(
        "No selected indicators found in the copy. Check the visible content and filename separately.",
      );
    if (b.reason) lines.push(reason[b.reason]);
    return lines;
  }

  function detail() {
    const panel = $("detail"),
      row = rows[selected],
      r = row.result;
    panel.replaceChildren();
    const head = put(panel, "div", undefined, "line"),
      title = put(head, "div");
    put(title, "div", alias(selected) + "   /   " + caption(r), "mini");
    put(
      title,
      "h2",
      r.coverage === "unavailable"
        ? "Could not inspect"
        : r.fields.length
          ? `${r.fields.length} metadata ${r.fields.length === 1 ? "flag" : "flags"}`
          : r.coverage === "partial"
            ? "Coverage incomplete"
            : "No selected fields flagged",
    );
    badge(head, r);
    if ($("names").checked) put(panel, "p", row.name, "faint").dir = "auto";
    if (r.reason) put(panel, "div", reason[r.reason], "issue");
    if (r.fields.length) {
      const body = put(panel, "div", undefined, "detailBody");
      for (const key of byOrder(r.fields)) {
        const [label, hint, level] = labels[key];
        const flag = put(body, "div", undefined, "flag");
        tile(
          flag,
          key === "location" || key === "identifier" || key === "identity"
            ? "eye"
            : "info",
          level,
        );
        const description = put(flag, "div");
        put(description, "h3", label);
        put(description, "p", hint);
      }
    } else if (r.coverage === "screened")
      put(
        panel,
        "p",
        "Only the listed metadata types were checked. The file can still disclose information through its contents or filename.",
      );
    if (row.copy) {
      const box = put(panel, "div", undefined, "compare");
      const pair = put(box, "div", undefined, "pair");
      put(pair, "h3", "Copy comparison · " + caption(row.copy.result));
      badge(pair, row.copy.result);
      if ($("names").checked)
        put(box, "p", row.copy.name, "faint").dir = "auto";
      for (const line of compare(row)) put(box, "p", line);
    }
    const guide = put(panel, "div", undefined, "guidebox");
    put(
      guide,
      "h3",
      r.coverage === "unavailable" ? "Manual review" : "Before sharing",
    );
    put(guide, "p", advice(r));
    const controls = put(panel, "div", undefined, "buttons");
    if (
      (!example && r.coverage !== "unavailable") ||
      (example && selected === 0)
    ) {
      const b = put(controls, "button", undefined, "primary");
      b.id = "compare";
      icon(b, "cycle");
      b.append(
        example
          ? "Try a revised copy"
          : row.copy
            ? "Check another copy"
            : "Check a copy",
      );
      b.onclick = () =>
        example
          ? inspect([makeFile(sampleCopy)], true, true)
          : $("copy").click();
    }
    if (example) {
      const b = put(controls, "button", "Choose my files");
      b.onclick = () => $("files").click();
    }
  }
  function redacted() {
    return {
      version: "1.1.0-preview.1",
      synthetic: example,
      scope:
        "Selected metadata indicators only. No finding is a guarantee of safe disclosure.",
      files: rows.map((row, i) => ({
        id: alias(i),
        ...row.result,
        action: advice(row.result),
        ...(row.copy
          ? { copy: row.copy.result, comparison: compare(row) }
          : {}),
      })),
    };
  }
  function paper() {
    const box = $("paper");
    box.replaceChildren();
    if (!rows.length) return;
    const data = redacted();
    put(box, "h1", "Exposure Lens");
    put(
      box,
      "h2",
      "File privacy review" + (example ? " · Fictional example" : ""),
    );
    put(box, "p", data.scope);
    for (const f of data.files) {
      const entry = put(box, "article");
      put(entry, "h2", f.id + " · " + caption(f) + " · " + classify(f)[0]);
      if (f.reason) put(entry, "p", reason[f.reason]);
      if (f.fields.length) put(entry, "p", namesOf(f.fields));
      put(entry, "p", f.action);
      if (f.copy) {
        put(
          entry,
          "h3",
          "Copy · " + caption(f.copy) + " · " + classify(f.copy)[0],
        );
        for (const line of f.comparison) put(entry, "p", line);
      }
    }
  }
  window.addEventListener("beforeprint", paper);
  $("export").onclick = () => {
    if (!rows.length) return;
    const url = URL.createObjectURL(
      new Blob([JSON.stringify(redacted(), null, 2) + "\n"], {
        type: "application/json",
      }),
    );
    const a = document.createElement("a");
    a.href = url;
    a.download =
      "Exposure-Lens-Metadata" + (example ? "-example" : "") + ".json";
    a.click();
    setTimeout(() => URL.revokeObjectURL(url), 30000);
  };
  $("printBtn").onclick = () => window.print();
  $("sample").onclick = () =>
    inspect(
      Object.keys(exampleFiles)
        .filter((k) => k !== sampleCopy)
        .map(makeFile),
      true,
    );
  $("files").onchange = () => {
    const inputs = [...$("files").files];
    $("files").value = "";
    inspect(inputs);
  };
  $("copy").onchange = () => {
    const inputs = [...$("copy").files];
    $("copy").value = "";
    inspect(inputs, false, true);
  };
  for (const id of ["again", "choose"])
    $(id).onclick = () => $("files").click();
  $("clear").onclick = () => {
    clear();
    $("choose").focus();
  };
  $("names").onchange = render;
  $("cancel").onclick = () => {
    stop();
    render();
    notice("Review canceled.");
  };
  $("help").onclick = () => $("about").showModal();
  $("dismiss").onclick = () => $("about").close();
  for (const e of ["dragover", "drop"])
    window.addEventListener(e, (x) => x.preventDefault());
  $("drop").ondragover = (e) => {
    e.preventDefault();
    $("drop").classList.add("over");
  };
  $("drop").ondragleave = () => $("drop").classList.remove("over");
  $("drop").ondrop = (e) => {
    e.preventDefault();
    $("drop").classList.remove("over");
    inspect([...e.dataTransfer.files]);
  };
  window.addEventListener("pagehide", clear);
  clear();
})();
