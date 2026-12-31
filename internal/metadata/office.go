package metadata

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"strings"
)

// This only reads a few selected parts in memory. Member names are never
// joined to filesystem paths. Reject ZIP64, split disks and huge directories.
func directoryOK(data []byte) bool {
	tail := data[max(0, len(data)-65557):]
	n := bytes.LastIndex(tail, []byte("PK\x05\x06"))
	if n < 0 || len(tail)-n < 22 {
		return false
	}
	end := tail[n:]
	// The declared directory must end at this record, including the
	// ordinary non-ZIP64 case when a comment is present.
	start := uint64(le.Uint32(end[16:]))
	size := uint64(le.Uint32(end[12:]))
	if start+size != uint64(len(data)-len(end)) {
		return false
	}
	return le.Uint32(end[4:]) == 0 && le.Uint16(end[8:]) == le.Uint16(end[10:]) &&
		le.Uint16(end[10:]) <= 4096 && le.Uint32(end[12:]) <= 2<<20 &&
		int(le.Uint16(end[20:]))+22 == len(end)
}

func (r *Result) office(data []byte) {
	if !directoryOK(data) {
		r.unavailable("archive")
		return
	}
	z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil || len(z.File) > 4096 {
		r.unavailable("archive")
		return
	}
	names := map[string]*zip.File{}
	primary := ""
	for _, f := range z.File {
		if len(f.Name) > 512 || f.Flags&1 != 0 {
			r.unavailable("archive")
			return
		}
		name := strings.ToLower(f.Name)
		if names[name] != nil || strings.Contains(name, "\\") || strings.HasPrefix(name, "/") || strings.Contains("/"+name, "/../") {
			r.unavailable("archive")
			return
		}
		names[name] = f
		format := map[string]string{"word/document.xml": "Word", "xl/workbook.xml": "Excel", "ppt/presentation.xml": "PowerPoint"}[name]
		if format != "" {
			if primary != "" {
				r.unavailable("archive")
				return
			}
			r.Format = format
			primary = name
		}
	}
	if names["[content_types].xml"] == nil || primary == "" {
		r.unavailable("unsupported")
		return
	}
	// Inspect by part name only for binary, annotation, note and media contents.
	for name := range names {
		switch {
		case strings.Contains(name, "/comments") || strings.Contains(name, "/threadedcomments/") || strings.HasPrefix(name, "ppt/notesslides/") && strings.HasSuffix(name, ".xml"):
			r.add("annotations")
		case strings.Contains(name, "/embeddings/") || strings.Contains(name, "/externallinks/") || strings.HasSuffix(name, "vbaproject.bin"):
			r.add("embedded")
		case strings.Contains(name, "/media/"):
			r.add("media")
		case strings.HasPrefix(name, "docprops/thumbnail."):
			r.add("preview")
		case name == "docprops/custom.xml" || strings.HasPrefix(name, "customxml/"):
			r.add("custom")
		case strings.HasPrefix(name, "xl/revisions/"):
			r.add("edits")
		}
	}
	budget := 8 << 20
	for _, name := range []string{"[content_types].xml", "docprops/core.xml", "docprops/app.xml", primary} {
		f := names[name]
		if f == nil {
			continue
		}
		cap := min(budget, small)
		if name == primary {
			cap = min(budget, 4<<20)
		}
		if cap <= 0 || f.UncompressedSize64 > uint64(cap) || f.CompressedSize64 > uint64(MaxBytes) {
			r.gap(limited)
			continue
		}
		reader, err := f.Open()
		if err != nil {
			r.gap(damaged)
			continue
		}
		part, err := io.ReadAll(io.LimitReader(reader, int64(cap)+1))
		reader.Close()
		budget -= len(part)
		if err != nil || len(part) > cap || uint64(len(part)) != f.UncompressedSize64 {
			r.gap(damaged)
			continue
		}
		if !r.officePart(name, primary, part) {
			r.gap(damaged)
		}
	}
}

func (r *Result) officePart(name, primary string, data []byte) bool {
	var stack []string
	root := map[string]string{"[content_types].xml": "Types", "docprops/core.xml": "coreProperties", "docprops/app.xml": "Properties", "word/document.xml": "document", "xl/workbook.xml": "workbook", "ppt/presentation.xml": "presentation"}[name]
	rootOK, declared := false, false
	ok := xmlTokens(data, func(t xml.Token) {
		switch x := t.(type) {
		case xml.StartElement:
			key := x.Name.Local
			if len(stack) == 0 {
				rootOK = key == root
			}
			stack = append(stack, key)
			if name == "[content_types].xml" && key == "Override" {
				for _, a := range x.Attr {
					if a.Name.Local == "PartName" && strings.EqualFold(a.Value, "/"+primary) {
						declared = true
					}
				}
			}
			if name == primary {
				switch key {
				case "ins", "del", "moveFrom", "moveTo", "trackRevisions", "cellIns", "cellDel", "rPrChange", "pPrChange":
					r.add("edits")
				case "sheet":
					for _, a := range x.Attr {
						if a.Name.Local == "state" && (a.Value == "hidden" || a.Value == "veryHidden") {
							r.add("hidden")
						}
					}
				case "vanish":
					r.add("hidden")
				}
			}
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if len(stack) >= 2 && strings.HasPrefix(name, "docprops/") && len(bytes.TrimSpace(x)) > 0 {
				r.tag(stack[len(stack)-1])
			}
		}
	})
	return ok && rootOK && (name != "[content_types].xml" || declared)
}
