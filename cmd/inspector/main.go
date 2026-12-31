//go:build js && wasm

// The browser worker passes only bytes. No filename, location, or JS reference
// is retained. Use the same parser and result structure as the native CLI.
package main

import (
	"encoding/json"
	"exposure-lens/internal/metadata"
	"syscall/js"
)

func main() {
	f := js.FuncOf(func(_ js.Value, args []js.Value) any {
		result := metadata.Unavailable("limit")
		if n := args[0].Get("byteLength").Int(); n >= 0 && n <= metadata.MaxBytes {
			b := make([]byte, n)
			if js.CopyBytesToGo(b, args[0]) == n {
				result = metadata.Inspect(b)
			}
		}
		encoded, _ := json.Marshal(result)
		return string(encoded)
	})
	js.Global().Set("screenMetadata", f)
	js.Global().Call("postMessage", "ready")
	select {}
}
