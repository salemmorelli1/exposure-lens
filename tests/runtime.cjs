// Exercise the actual embedded Go runtime and WASM on both runner OSs.
// No network dependencies. The UI only ever passes ArrayBuffers to the worker.
const fs = require("node:fs");
const assert = require("node:assert/strict");
const { Worker } = require("node:worker_threads");
const { once } = require("node:events");
const { createHash } = require("node:crypto");
const doc = fs.readFileSync("build/Exposure-Lens-Metadata.html", "utf8");
function payload(id) {
  const tag = `id="${id}">`;
  const start = doc.indexOf(tag);
  assert.notEqual(start, -1);
  return doc.slice(start + tag.length, doc.indexOf("</script>", start));
}
const app = doc.split("<script>")[1].split("</script>")[0];
const digest = createHash("sha256").update(app).digest("base64");
assert(doc.includes(`'sha256-${digest}'`));
new (require("node:vm").Script)(app);
const examples = JSON.parse(payload("examples"));
const shim = `
const {parentPort}=require("node:worker_threads");
globalThis.self=globalThis;
globalThis.postMessage=x=>parentPort.postMessage(x);
parentPort.on('message',data=>self.onmessage({data}));
`;
const worker = new Worker(shim + payload("worker"), { eval: true });
const timer = setTimeout(() => {
  console.error("Worker timed out");
  process.exit(1);
}, 30000);
async function send(data) {
  const next = once(worker, "message");
  worker.postMessage(data);
  return (await next)[0];
}
async function run() {
  assert.equal(await send(payload("module")), "ready");
  const expected = {
    "Example photo.jpg": ["JPEG", "screened", 5],
    "Example draft.docx": ["Word", "screened", 3],
    "Example brief.pdf": ["PDF", "partial", 4],
    "Example icon.png": ["PNG", "screened", 0],
    "Example revision.jpg": ["JPEG", "screened", 0],
  };
  for (const [key, expect] of Object.entries(expected)) {
    const value = await send(
      Uint8Array.from(Buffer.from(examples[key], "base64")).buffer,
    );
    assert.deepEqual(
      [value.format, value.coverage, value.fields.length],
      expect,
    );
    assert.doesNotMatch(
      JSON.stringify(value),
      /Fictional|EXAMPLE|owner|\.jpg/i,
    );
  }
  assert.equal((await send(new ArrayBuffer(1))).coverage, "unavailable");
  console.log(
    "Verified five synthetic files and one unknown input using the packaged worker.",
  );
}
run()
  .catch((e) => {
    console.error(e);
    process.exitCode = 1;
  })
  .finally(() => {
    clearTimeout(timer);
    worker.terminate();
  });
