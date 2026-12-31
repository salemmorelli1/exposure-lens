//go:build inspector

package main

import _ "embed"

//go:embed build/Exposure-Lens-Metadata.html
var bundledInspector []byte

func init() { inspector = bundledInspector }
