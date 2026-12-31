package metadata

import "bytes"

// A bounded reader for variable-width integers in HEIF item tables. Reject
// anything larger than a complete input file before converting to a Go int.
type cursor struct {
	b   []byte
	bad bool
}

func (c *cursor) take(n int) []byte {
	if c.bad || n < 0 || n > len(c.b) {
		c.bad = true
		return nil
	}
	v := c.b[:n]
	c.b = c.b[n:]
	return v
}
func (c *cursor) uint(n int) int {
	if n > 8 {
		c.bad = true
		return 0
	}
	a := uint64(0)
	for _, p := range c.take(n) {
		a = a<<8 | uint64(p)
	}
	if a > MaxBytes {
		c.bad = true
		return 0
	}
	return int(a)
}

type box struct {
	kind string
	data []byte
}

func boxes(data []byte) ([]box, bool) {
	c := cursor{b: data}
	var list []box
	for len(c.b) > 0 && !c.bad {
		if len(list) >= 2048 {
			return nil, false
		}
		n := c.uint(4)
		typ := string(c.take(4))
		h := 8
		switch n {
		case 0:
			n = len(c.b) + 8
		case 1:
			n = c.uint(8)
			h = 16
		}
		v := c.take(n - h)
		if c.bad {
			return nil, false
		}
		list = append(list, box{typ, v})
	}
	return list, !c.bad
}
func (r *Result) heif(file []byte) {
	list, ok := boxes(file)
	if !ok || len(list) == 0 || len(list[0].data) < 8 {
		r.unavailable(damaged)
		return
	}
	known := false
	brand := list[0].data
	for i := 0; i+4 <= len(brand) && i < 1024; i += 4 {
		if i == 4 {
			continue
		}
		switch string(brand[i : i+4]) {
		case "heic", "heix", "mif1", "hevc", "hevx", "avif", "msf1":
			known = true
		}
	}
	if !known {
		*r = Unavailable("unsupported")
		return
	}
	var meta, info, loc, inline []byte
	for _, b := range list {
		if b.kind == "meta" {
			if meta != nil {
				r.gap(extra)
			}
			meta = b.data
		}
	}
	if len(meta) < 4 {
		r.unavailable(extra)
		return
	}
	children, ok := boxes(meta[4:])
	if !ok {
		r.unavailable(damaged)
		return
	}
	for _, b := range children {
		switch b.kind {
		case "iinf":
			if info != nil {
				r.gap(extra)
			}
			info = b.data
		case "iloc":
			if loc != nil {
				r.gap(extra)
			}
			loc = b.data
		case "idat":
			if inline != nil {
				r.gap(extra)
			}
			inline = b.data
		}
	}
	if len(info) < 6 || len(loc) < 8 {
		r.unavailable(damaged)
		return
	}
	ic := cursor{b: info}
	ver := ic.uint(1)
	ic.take(3)
	width := 2
	if ver > 0 {
		width = 4
	}
	count := ic.uint(width)
	items, ok := boxes(ic.b)
	if !ok || ic.bad || len(items) != count || count == 0 {
		r.unavailable(damaged)
		return
	}
	kinds := map[int]string{}
	for _, i := range items {
		if i.kind != "infe" || len(i.data) < 12 || i.data[0] < 2 || i.data[0] > 3 {
			r.gap(extra)
			continue
		}
		c := cursor{b: i.data[4:]}
		idWidth := 2
		if i.data[0] == 3 {
			idWidth = 4
		}
		id := c.uint(idWidth)
		protection := c.uint(2)
		kind := string(c.take(4))
		if c.bad {
			r.gap(damaged)
			continue
		}
		if protection != 0 {
			r.gap("protected")
			continue
		}
		if kind == "Exif" || (kind == "mime" && bytes.Contains(c.b, []byte("rdf+xml"))) {
			if _, dup := kinds[id]; dup {
				r.gap(damaged)
			}
			kinds[id] = kind
		} else if kind == "mime" {
			r.gap(extra)
		}
	}
	// iloc versions 0-2 can address data in the file or an inline idat box.
	c := cursor{b: loc}
	ver = c.uint(1)
	c.take(3)
	if ver > 2 {
		r.gap(extra)
		return
	}
	a, b := c.uint(1), c.uint(1)
	offLen, sizeLen, baseLen, indexLen := a>>4, a&15, b>>4, b&15
	if ver == 0 {
		indexLen = 0
	}
	idWidth := 2
	if ver == 2 {
		idWidth = 4
	}
	n := c.uint(idWidth)
	if n == 0 || n > 2048 {
		r.gap(damaged)
		return
	}
	remaining := small * 2
	for i := 0; i < n; i++ {
		id := c.uint(idWidth)
		method := 0
		if ver > 0 {
			method = c.uint(2)
		}
		ref, base, nparts := c.uint(2), c.uint(baseLen), c.uint(2)
		if c.bad || nparts > 128 {
			r.gap(damaged)
			return
		}
		kind, needed := kinds[id]
		src := file
		if method == 1 {
			src = inline
		}
		if needed && (method > 1 || ref != 0 || nparts == 0) {
			r.gap(extra)
			needed = false
		}
		var packet []byte
		for j := 0; j < nparts; j++ {
			c.take(indexLen)
			off := base + c.uint(offLen)
			size := c.uint(sizeLen)
			if c.bad {
				r.gap(damaged)
				return
			}
			if !needed {
				continue
			}
			if size <= 0 || off+size > len(src) {
				r.gap(damaged)
				return
			}
			if size > remaining || size+len(packet) > small {
				r.gap(limited)
				return
			}
			remaining -= size
			packet = append(packet, src[off:off+size]...)
		}
		if !needed {
			continue
		}
		delete(kinds, id)
		if kind == "Exif" {
			if len(packet) < 4 || uint64(be.Uint32(packet))+4 >= uint64(len(packet)) {
				r.gap(damaged)
				continue
			}
			r.exif(packet[4+int(be.Uint32(packet)):])
		} else {
			r.xmp(packet)
		}
	}
	if len(kinds) != 0 || c.bad {
		r.gap(extra)
	}
}
