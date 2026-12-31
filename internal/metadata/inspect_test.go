package metadata

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"hash/crc32"
	"os"
	"slices"
	"strings"
	"testing"
)

func examples(t testing.TB) map[string][]byte {
	t.Helper()
	raw, err := os.ReadFile("../../cmd/pack/assets/samples.json")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]string
	if err = json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	b := map[string][]byte{}
	for k, v := range m {
		b[k], err = base64.StdEncoding.DecodeString(v)
		if err != nil {
			t.Fatal(err)
		}
	}
	return b
}

func TestOfflineExamples(t *testing.T) {
	files := examples(t)
	rows := []struct{ file, format, coverage, fields string }{
		{"Example photo.jpg", "JPEG", "screened", "dates device identifier identity location"},
		{"Example revision.jpg", "JPEG", "screened", ""},
		{"Example draft.docx", "Word", "screened", "edits identity text"},
		{"Example brief.pdf", "PDF", "partial", "dates identity software text"},
		{"Example icon.png", "PNG", "screened", ""},
	}
	for _, row := range rows {
		t.Run(row.file, func(t *testing.T) {
			got := Inspect(files[row.file])
			if got.Format != row.format || got.Coverage != row.coverage || strings.Join(got.Fields, " ") != row.fields {
				t.Fatal(got)
			}
			raw, _ := json.Marshal(got)
			if bytes.Contains(raw, []byte("Fictional")) || bytes.Contains(raw, []byte("EXAMPLE")) {
				t.Fatal("field value leaked")
			}
		})
	}
}
func boxBytes(kind string, b []byte) []byte {
	return bytes.Join([][]byte{be.AppendUint32(nil, uint32(len(b)+8)), []byte(kind), b}, nil)
}
func heif(exif []byte) []byte {
	// Inline HEIF item, iloc v1, with one-byte offsets and two-byte lengths.
	item := boxBytes("infe", append([]byte{2, 0, 0, 0, 0, 1, 0, 0}, []byte("Exif\x00")...))
	iinf := boxBytes("iinf", append([]byte{0, 0, 0, 0, 0, 1}, item...))
	payload := append([]byte{0, 0, 0, 6}, exif...)
	location := []byte{1, 0, 0, 0, 0x12, 0, 0, 1, 0, 1, 0, 1, 0, 0, 0, 1, 0}
	iloc := boxBytes("iloc", be.AppendUint16(location, uint16(len(payload))))
	meta := boxBytes("meta", bytes.Join([][]byte{make([]byte, 4), iinf, iloc, boxBytes("idat", payload)}, nil))
	return append(boxBytes("ftyp", []byte("heic\x00\x00\x00\x00mif1")), meta...)
}
func pngChunk(k string, v []byte) []byte {
	a := append([]byte(k), v...)
	return be.AppendUint32(append(be.AppendUint32(nil, uint32(len(v))), a...), crc32.ChecksumIEEE(a))
}
func TestPhotoContainers(t *testing.T) {
	s := examples(t)
	jpg := s["Example photo.jpg"]
	i := bytes.Index(jpg, exifHeader)
	exif := jpg[i : i+int(be.Uint16(jpg[i-2:]))-2]
	flat := s["Example icon.png"]
	mid := bytes.Join([][]byte{flat[:33], pngChunk("eXIf", exif[6:]), flat[33:]}, nil)
	if got := Inspect(mid); got.Coverage != "screened" || !slices.Contains(got.Fields, "location") {
		t.Fatal(got)
	}
	if got := Inspect(heif(exif)); got.Coverage != "screened" || !slices.Contains(got.Fields, "location") {
		t.Fatal(got)
	}
	web := []byte("WEBPVP8L\x01\x00\x00\x00X\x00EXIF")
	web = append(le.AppendUint32(web, uint32(len(exif))), exif...)
	if len(web)%2 != 0 {
		web = append(web, 0)
	}
	w := append(le.AppendUint32([]byte("RIFF"), uint32(len(web))), web...)
	if got := Inspect(w); got.Coverage != "screened" || !slices.Contains(got.Fields, "identifier") {
		t.Fatal(got)
	}
	packet := []byte(`<x xmlns:t="urn:x" t:GPSLatitude="REDACT-CANARY"><t:Creator>NO-NAME</t:Creator></x>`)
	body := append([]byte("XML:com.adobe.xmp\x00\x00\x00\x00\x00"), packet...)
	page := bytes.Join([][]byte{flat[:33], pngChunk("iTXt", body), flat[33:]}, nil)
	if got := Inspect(page); got.Coverage != "screened" || strings.Join(got.Fields, " ") != "identity location xmp" {
		t.Fatal(got)
	}
	page[42] ^= 1
	if got := Inspect(page); got.Coverage != "partial" {
		t.Fatal(got)
	}
}
func TestLittleEndianExif(t *testing.T) {
	b := []byte{'I', 'I', 42, 0, 8, 0, 0, 0, 1, 0, 15, 1, 2, 0, 2, 0, 0, 0, 'A', 0, 0, 0, 0, 0, 0, 0}
	r := Result{Coverage: "screened"}
	r.exif(b)
	if !slices.Contains(r.Fields, "device") || r.Coverage != "screened" {
		t.Fatal(r)
	}
	b[len(b)-4] = 8
	r.exif(b)
	if r.Coverage != "partial" {
		t.Fatal("loop accepted")
	}
}

func pkg(entries ...string) []byte {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for i := 0; i < len(entries); i += 2 {
		f, err := w.Create(entries[i])
		if err != nil {
			panic(err)
		}
		if _, err = f.Write([]byte(entries[i+1])); err != nil {
			panic(err)
		}
	}
	if e := w.Close(); e != nil {
		panic(e)
	}
	return b.Bytes()
}
func sheet(more ...string) []byte {
	a := []string{"[Content_Types].xml", `<Types><Override PartName="/xl/workbook.xml"/></Types>`, "xl/workbook.xml", `<workbook><sheet state="veryHidden"/></workbook>`}
	return pkg(append(a, more...)...)
}

func TestOfficeLimits(t *testing.T) {
	const core = "docProps/core.xml"
	rows := []struct {
		label            string
		b                []byte
		coverage, fields string
	}{
		{"hidden and author", sheet(core, `<coreProperties><creator>REDACT-CANARY</creator></coreProperties>`), "screened", "hidden identity"},
		{"empty value", sheet(core, `<coreProperties><creator>  </creator></coreProperties>`), "screened", "hidden"},
		{"comments", sheet("xl/comments1.xml", "x", "xl/media/photo.jpg", "x", "xl/embeddings/item", "x"), "screened", "annotations embedded hidden media"},
		{"bad XML", sheet(core, "<broken>"), "partial", "hidden"},
		{"directive", sheet(core, "<!DOCTYPE coreProperties><coreProperties/>"), "partial", "hidden"},
		{"too large", sheet(core, strings.Repeat("x", small+1)), "partial", "hidden"},
		{"duplicate", sheet(core, "a", strings.ToUpper(core), "b"), "unavailable", ""},
		{"unrelated archive", pkg(core, "<data/>"), "unavailable", ""},
		{"not a document", pkg("foo", "no"), "unavailable", ""},
		{"invalid directory", sheet()[:30], "unavailable", ""},
		{"ambiguous", sheet("ppt/presentation.xml", "<presentation/>"), "unavailable", ""},
	}
	for _, x := range rows {
		t.Run(x.label, func(t *testing.T) {
			got := Inspect(x.b)
			if got.Coverage != x.coverage || strings.Join(got.Fields, " ") != x.fields {
				t.Fatal(got)
			}
			raw, _ := json.Marshal(got)
			if bytes.Contains(raw, []byte("REDACT-CANARY")) {
				t.Fatal("metadata disclosed")
			}
		})
	}
}
func TestUncertainty(t *testing.T) {
	for _, x := range [][]byte{nil, []byte("plain"), {0xff, 0xd8, 0xff}, {137, 80, 78, 71, 13, 10, 26, 10}, []byte("RIFF0000WEBP"), []byte("1234ftypheic"), []byte("%PDF-1.4\n/Author (name)"), []byte("%PDF-1.5 /Encrypt 2 0 R %%EOF"), make([]byte, MaxBytes+1)} {
		if got := Inspect(x); got.Coverage == "screened" || got.Fields == nil {
			t.Fatalf("unexpected assessment %+v", got)
		}
	}
	r := Inspect([]byte("%PDF-1.4\n/Authoritative (x)\n%%EOF"))
	if r.Coverage != "partial" || len(r.Fields) > 0 {
		t.Fatal(r)
	}
}
func FuzzInspect(f *testing.F) {
	for _, b := range examples(f) {
		f.Add(b)
	}
	f.Add(heif(exifHeader))
	f.Add(sheet())
	f.Add([]byte("RIFF0000WEBP"))
	f.Fuzz(func(t *testing.T, b []byte) {
		r := Inspect(b)
		if r.Fields == nil || len(r.Fields) > 20 || !slices.IsSorted(r.Fields) {
			t.Fatal("unexpected result schema")
		}
		data, err := json.Marshal(r)
		if err != nil || len(data) > 600 {
			t.Fatal("unbounded result")
		}
	})
}
