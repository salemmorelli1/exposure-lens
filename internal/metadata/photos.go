package metadata

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
)

var exifHeader = []byte("Exif\x00\x00")

func (r *Result) exif(b []byte) {
	b = bytes.TrimPrefix(b, exifHeader)
	if len(b) < 8 || len(b) > small {
		r.gap(damaged)
		return
	}
	var order binary.ByteOrder
	switch string(b[:2]) {
	case "II":
		order = le
	case "MM":
		order = be
	default:
		r.gap(damaged)
		return
	}
	if order.Uint16(b[2:]) != 42 {
		r.gap(damaged)
		return
	}
	type dir struct {
		offset       uint32
		gps, chained bool
	}
	queue := []dir{{order.Uint32(b[4:]), false, true}}
	seen := map[uint32]bool{}
	packetBudget := len(b)
	sizes := [...]int{0, 1, 1, 2, 4, 8, 1, 1, 2, 4, 8, 4, 8, 4}
	for len(queue) > 0 {
		d := queue[0]
		queue = queue[1:]
		if len(seen) >= 12 || seen[d.offset] || d.offset < 8 || uint64(d.offset)+2 > uint64(len(b)) {
			r.gap(damaged)
			return
		}
		seen[d.offset] = true
		start := int(d.offset)
		n := int(order.Uint16(b[start:]))
		end := start + 2 + 12*n
		if n > 1024 || end > len(b) || (d.chained && end+4 > len(b)) {
			r.gap(damaged)
			return
		}
		for i := start + 2; i < end; i += 12 {
			row := b[i : i+12]
			tag, typ, count := order.Uint16(row), order.Uint16(row[2:]), order.Uint32(row[4:])
			if typ == 0 || int(typ) >= len(sizes) {
				r.gap(extra)
				continue
			}
			if count == 0 {
				continue
			}
			size := uint64(sizes[typ]) * uint64(count)
			value := row[8:]
			if size > 4 {
				off := uint64(order.Uint32(value))
				if off+size > uint64(len(b)) {
					r.gap(damaged)
					continue
				}
				value = b[off : off+size]
			} else {
				value = value[:size]
			}
			if d.gps {
				if tag >= 1 && tag <= 31 {
					r.add("location")
				}
				continue
			}
			if typ == 2 && value[0] == 0 {
				continue
			}
			switch tag {
			case 0x8769, 0x8825, 0xa005:
				if len(value) != 4 || count != 1 {
					r.gap(damaged)
					continue
				}
				queue = append(queue, dir{order.Uint32(value), tag == 0x8825, false})
			case 0x010f, 0x0110, 0xa433, 0xa434:
				r.add("device")
			case 0x013b, 0x8298, 0xa430, 0x9c9d:
				r.add("identity")
			case 0xa431, 0xa435, 0xa420:
				r.add("identifier")
			case 0x0132, 0x9003, 0x9004, 0x9010, 0x9011, 0x9012:
				r.add("dates")
			case 0x0131:
				r.add("software")
			case 0x9286, 0x010e, 0x9c9b, 0x9c9c, 0x9c9e, 0x9c9f:
				r.add("text")
			case 0x927c:
				r.add("maker")
			case 0x0201:
				r.add("preview")
			case 0x02bc:
				packetBudget -= len(value)
				if packetBudget < 0 {
					r.gap(limited)
					return
				}
				r.xmp(value)
			case 0x83bb:
				r.add("iptc")
			}
		}
		// The primary IFD chain can lead to a thumbnail. Some writers place
		// data immediately after the final entry of GPS and Exif subdirectories.
		if !d.chained {
			continue
		}
		if next := order.Uint32(b[end:]); next != 0 {
			queue = append(queue, dir{next, false, true})
		}
	}
}

func (r *Result) jpeg(b []byte) {
	if len(b) < 4 || !bytes.HasSuffix(b, []byte{255, 217}) {
		r.gap(damaged)
	}
	p := 2
	frame := false
	for segments := 0; p < len(b) && segments < 4096; segments++ {
		if b[p] != 255 {
			break
		}
		for p < len(b) && b[p] == 255 {
			p++
		}
		if p+3 > len(b) {
			break
		}
		m := b[p]
		p++
		n := int(be.Uint16(b[p:]))
		if n < 2 || n > len(b)-p {
			break
		}
		v := b[p+2 : p+n]
		p += n
		switch m {
		case 0xc0, 0xc1, 0xc2, 0xc3, 0xc5, 0xc6, 0xc7, 0xc9, 0xca, 0xcb, 0xcd, 0xce, 0xcf:
			frame = len(v) >= 6
		case 0xda:
			if !frame || len(v) < 4 || p >= len(b)-2 {
				r.gap(damaged)
			}
			return
		case 0xe1:
			xmp := []byte("http://ns.adobe.com/xap/1.0/\x00")
			switch {
			case bytes.HasPrefix(v, exifHeader):
				r.exif(v)
			case bytes.HasPrefix(v, xmp):
				r.xmp(v[len(xmp):])
			default:
				r.gap(extra)
			}
		case 0xed:
			r.add("iptc")
		case 0xfe:
			if len(v) > 0 {
				r.add("text")
			}
		}
	}
	r.gap(damaged)
}

func (r *Result) png(b []byte) {
	p := 8
	pixels := false
	for parts := 0; p+12 <= len(b) && parts < 8192; parts++ {
		n := uint64(be.Uint32(b[p:]))
		if n > uint64(len(b)-p-12) {
			break
		}
		kind := string(b[p+4 : p+8])
		v := b[p+8 : p+8+int(n)]
		if crc32.ChecksumIEEE(b[p+4:p+8+int(n)]) != be.Uint32(b[p+8+int(n):]) {
			r.gap(damaged)
		}
		if parts == 0 && (kind != "IHDR" || n != 13) {
			r.gap(damaged)
		}
		p += 12 + int(n)
		switch kind {
		case "eXIf":
			r.exif(v)
		case "tIME":
			r.add("dates")
		case "tEXt", "iTXt", "zTXt":
			i := bytes.IndexByte(v, 0)
			if i < 1 || i > 79 {
				r.gap(damaged)
				continue
			}
			key := string(v[:i])
			r.tag(key)
			if key == "XML:com.adobe.xmp" && kind == "iTXt" && bytes.HasPrefix(v[i+1:], []byte{0, 0, 0, 0}) {
				r.xmp(v[i+5:])
				continue
			}
			r.add("text")
			if kind == "zTXt" || kind == "iTXt" && (len(v) <= i+1 || v[i+1] != 0) {
				r.gap(extra)
			}
		case "IDAT":
			pixels = pixels || n > 0
		case "IEND":
			if !pixels || p != len(b) || n != 0 {
				r.gap(damaged)
			}
			return
		}
	}
	r.gap(damaged)
}

func (r *Result) webp(b []byte) {
	if uint64(le.Uint32(b[4:]))+8 != uint64(len(b)) {
		r.gap(damaged)
	}
	p := 12
	pixels := false
	for chunks := 0; p+8 <= len(b) && chunks < 8192; chunks++ {
		n := uint64(le.Uint32(b[p+4:]))
		if n > uint64(len(b)-p-8) {
			break
		}
		v := b[p+8 : p+8+int(n)]
		switch string(b[p : p+4]) {
		case "VP8 ", "VP8L", "ANMF":
			pixels = pixels || n > 0
		case "EXIF":
			r.exif(v)
		case "XMP ":
			r.xmp(v)
		}
		p += 8 + int(n) + int(n%2)
	}
	if p != len(b) || !pixels {
		r.gap(damaged)
	}
}
