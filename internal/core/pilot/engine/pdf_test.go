package engine

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"strings"
	"testing"
)

const aPage = "<</Type /Page /Parent 1 0 R>>\n"

func packed(text string) string {
	var out bytes.Buffer
	to := zlib.NewWriter(&out)
	_, _ = to.Write([]byte(text))
	_ = to.Close()
	return out.String()
}

func objectStream(body string) string {
	return fmt.Sprintf("7 0 obj\n<</Filter /FlateDecode /Type /ObjStm /N 1 /First 4 /Length %d>>\nstream\r\n%s\nendstream\nendobj\n", len(body), body)
}

func aPDF(parts ...string) []byte {
	return []byte("%PDF-1.7\n1 0 obj\n<</Type /Pages /Count 1>>\nendobj\n" + strings.Join(parts, "") + "trailer\n<</Root 2 0 R>>\n%%EOF")
}

func TestPDFPages(t *testing.T) {
	half := packed(strings.Repeat(" ", maxUnpacked/2+1) + aPage)
	for name, c := range map[string]struct {
		pdf   []byte
		pages int
		ok    bool
	}{
		"plain":                          {aPDF(aPage, aPage, aPage), 3, true},
		"in object streams":              {aPDF(objectStream(packed(aPage+aPage)), objectStream(packed(aPage)), aPage), 4, true},
		"type before filter":             {aPDF("7 0 obj\n<</Type/ObjStm/Filter/FlateDecode>>stream\n" + packed("<</Type/Page/Parent 1 0 R>>") + "\nendstream"), 1, true},
		"an object stream as plain text": {aPDF("7 0 obj\n<</Type /ObjStm /N 1>>\nstream\n" + aPage + "endstream\nendobj\n"), 1, true},
		"plain and too long":             {aPDF(strings.Repeat(aPage, 50)), 21, true},
		"in object streams and too long": {aPDF(objectStream(packed(strings.Repeat(aPage, 15))), objectStream(packed(strings.Repeat(aPage, 15)))), 21, true},
		"locked":                         {aPDF(aPage, "trailer\n<</Encrypt 9 0 R>>\n"), 0, false},
		"no page":                        {aPDF(), 0, false},
		"a stream that is not zlib":      {aPDF(aPage, objectStream("not zlib at all")), 0, false},
		"a stream that is cut off":       {aPDF(aPage, objectStream(packed(strings.Repeat(aPage, 9))[:20])), 0, false},
		"a stream without an end":        {aPDF(aPage, "7 0 obj\n<</Type /ObjStm /Filter /FlateDecode>>\nstream\n"), 0, false},
		"unpacks within the cap":         {aPDF(objectStream(half)), 1, true},
		"unpacks past the cap":           {aPDF(objectStream(half), objectStream(half)), 0, false},
	} {
		if pages, ok := pdfPages(c.pdf, maxPages); pages != c.pages || ok != c.ok {
			t.Errorf("%s: %d pages, %v; want %d, %v", name, pages, ok, c.pages, c.ok)
		}
	}
}
