// Run in a disposable worker. Untrusted byte buffers are never evaluated.
async function boot(payload) {
  const bin = Uint8Array.from(atob(payload), (c) => c.charCodeAt(0));
  const inflating = new Blob([bin])
    .stream()
    .pipeThrough(new DecompressionStream("gzip"));
  const bytes = await new Response(inflating).arrayBuffer();
  const go = new Go();
  const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
  await go.run(instance);
  throw Error("Worker stopped");
}
self.onmessage = ({ data }) => {
  if (typeof data === "string") {
    boot(data).catch(() => postMessage("failed"));
    return;
  }
  try {
    postMessage(JSON.parse(self.screenMetadata(new Uint8Array(data))));
  } catch {
    postMessage("failed");
  }
};
