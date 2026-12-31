// Package metadata screens explicit file bytes for selected metadata indicators.
// Results contain only fixed labels. Parsed values, paths and file identifiers
// must never leave this package.
package metadata

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"io"
	"slices"
	"strings"
)

const (
	MaxBytes = 32 << 20
	MaxFiles = 20
	MaxBatch = 128 << 20
	small    = 2 << 20
)

type Result struct {
	Format   string   `json:"format"`
	Coverage string   `json:"coverage"`
	Reason   string   `json:"reason,omitempty"`
	Fields   []string `json:"fields"`
}

func Unavailable(reason string) Result {
	return Result{"Unknown", "unavailable", reason, []string{}}
}

const (
	damaged = "invalid"
	limited = "limit"
	extra   = "additional"
)

func (r *Result) add(key string) {
	if !slices.Contains(r.Fields, key) {
		r.Fields = append(r.Fields, key)
	}
}
func (r *Result) gap(why string) {
	if r.Coverage == "screened" || why == damaged || why == limited {
		r.Coverage = "partial"
		r.Reason = why
	}
}
func (r *Result) unavailable(why string) {
	r.Coverage = "unavailable"
	r.Reason = why
}

var be = binary.BigEndian
var le = binary.LittleEndian

// Inspect never decodes images, runs active content or follows embedded links.
func Inspect(data []byte) Result {
	if len(data) > MaxBytes {
		return Unavailable(limited)
	}
	if len(data) == 0 {
		return Unavailable("empty")
	}
	r := Result{Coverage: "screened", Fields: []string{}}
	switch {
	case bytes.HasPrefix(data, []byte{0xff, 0xd8}):
		r.Format = "JPEG"
		r.jpeg(data)
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		r.Format = "PNG"
		r.png(data)
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		r.Format = "WebP"
		r.webp(data)
	case len(data) >= 12 && string(data[4:8]) == "ftyp":
		r.Format = "HEIF"
		r.heif(data)
	case bytes.HasPrefix(data, []byte("PK\x03\x04")):
		r.Format = "ZIP"
		r.office(data)
	case bytes.HasPrefix(data, []byte("%PDF-")):
		r.Format = "PDF"
		r.pdf(data)
	case bytes.HasPrefix(data, []byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1}):
		return Unavailable("legacy")
	default:
		return Unavailable("unsupported")
	}
	slices.Sort(r.Fields)
	return r
}

// Consume only bounded XML tokens. Directives are unnecessary for metadata.
// The XML decoder uses no external resolver or user-supplied entity map.
func xmlTokens(data []byte, visit func(xml.Token)) bool {
	d := xml.NewDecoder(bytes.NewReader(data))
	depth, roots := 0, 0
	for count := 0; count < 160000; count++ {
		t, e := d.Token()
		if e == io.EOF {
			return depth == 0 && roots == 1
		}
		if e != nil {
			return false
		}
		switch x := t.(type) {
		case xml.StartElement:
			if depth == 0 {
				roots++
			}
			depth++
			if roots > 1 || depth > 96 || len(x.Attr) > 512 {
				return false
			}
		case xml.EndElement:
			depth--
		case xml.Directive:
			return false
		case xml.CharData:
			if depth == 0 && len(bytes.TrimSpace(x)) > 0 {
				return false
			}
		}
		visit(t)
	}
	return false
}

func (r *Result) tag(name string) {
	if len(name) > 96 {
		return
	}
	switch strings.ToLower(name) {
	case "gpslatitude", "gpslongitude", "gpsdestlatitude", "gpsdestlongitude", "gpsaltitude", "location", "locationshown", "locationcreated", "sublocation", "city", "geotag", "gps":
		r.add("location")
	case "author", "artist", "creator", "lastmodifiedby", "company", "manager", "copyright", "rights", "ownername", "cameraownername", "by-line", "contact":
		r.add("identity")
	case "serialnumber", "bodyserialnumber", "lensserialnumber", "imageuniqueid", "documentid", "instanceid", "originaldocumentid", "uniqueid":
		r.add("identifier")
	case "make", "model", "lens", "lensmodel", "lensmake", "cameramodelname":
		r.add("device")
	case "created", "modified", "lastprinted", "creation time", "datetimeoriginal", "datetime", "createdate", "modifydate", "metadatadate", "datetimedigitized", "gpsdatestamp":
		r.add("dates")
	case "software", "application", "creatortool", "producer":
		r.add("software")
	case "description", "title", "subject", "keywords", "comment", "category", "headline", "usercomment", "caption", "instructions", "contentstatus":
		r.add("text")
	}
}

func (r *Result) xmp(data []byte) {
	if len(data) > small {
		r.gap(limited)
		return
	}
	r.add("xmp")
	if !xmlTokens(bytes.Trim(data, "\x00 \t\r\n"), func(t xml.Token) {
		if s, ok := t.(xml.StartElement); ok {
			if s.Name.Space != "http://www.w3.org/1999/02/22-rdf-syntax-ns#" {
				r.tag(s.Name.Local)
			}
			for _, a := range s.Attr {
				if a.Name.Space != "xmlns" && strings.TrimSpace(a.Value) != "" {
					r.tag(a.Name.Local)
				}
			}
		}
	}) {
		r.gap(extra)
	}
}

// PDF coverage is deliberately partial. These are dictionary-key hints,
// including possible matches outside the active revision. No stream decoding.
func (r *Result) pdf(data []byte) {
	if !bytes.Contains(data[max(0, len(data)-4096):], []byte("%%EOF")) {
		r.unavailable(damaged)
		return
	}
	if bytes.Contains(data, []byte("/Encrypt")) {
		r.unavailable("protected")
		return
	}
	r.gap("pdf")
	for _, f := range []struct{ k, v string }{
		{"/Author", "identity"}, {"/Creator", "software"}, {"/Producer", "software"},
		{"/CreationDate", "dates"}, {"/ModDate", "dates"}, {"/Title", "text"}, {"/Subject", "text"},
		{"/Keywords", "text"}, {"/Metadata", "xmp"}, {"/EmbeddedFiles", "embedded"}, {"/Annots", "annotations"},
	} {
		rest := data
		for len(rest) > 0 {
			i := bytes.Index(rest, []byte(f.k))
			if i < 0 {
				break
			}
			rest = rest[i+len(f.k):]
			if len(rest) > 0 && bytes.IndexByte([]byte(" \n\r\t\x00\f([</%"), rest[0]) >= 0 {
				r.add(f.v)
				break
			}
		}
	}
}
