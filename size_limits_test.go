package zpl

import (
	"encoding/hex"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"
)

// pcxDownload is a ~DY download of a PCX whose header declares the given
// sizes but which holds almost no pixel data.
func pcxDownload(name string, w, h, planes, stride int) string {
	b := make([]byte, 130)
	b[0], b[1], b[2], b[3] = 0x0A, 5, 1, 8
	b[8], b[9] = byte(w-1), byte((w-1)>>8)
	b[10], b[11] = byte(h-1), byte((h-1)>>8)
	b[65], b[66], b[67] = byte(planes), byte(stride), byte(stride>>8)
	return fmt.Sprintf("~DY%s,A,X,%d,0,%X\n", name, len(b), b)
}

// Sizes a download declares must not decide how much memory or time it takes.
func TestDeclaredSizesAreLimited(t *testing.T) {
	const label = "^XA^PW100^LL100^FO10,10^GB20,20,20^FS^XZ"
	var fonts, stored strings.Builder
	fonts.WriteString("~DBR:T.FNT,N,10,10,8,2,1,X,")
	for i := range 200 {
		fmt.Fprintf(&fonts, "#%04X.8000.8000.0.8.10.FF", 0x100+i)
	}
	for i := range 200 {
		fmt.Fprintf(&stored, "~DBR:F%d.FNT,N,10,10,8,2,1,X,#0041.8000.8000.0.8.10.FF\n", i)
	}
	cases := map[string]struct{ zpl, warning string }{
		"pcx pixels":        {pcxDownload("R:A", 65535, 65535, 1, 65535), "too large"},
		"pcx planes":        {pcxDownload("R:A", 65535, 65535, 255, 65535), "PCX"},
		"pcx stride":        {pcxDownload("R:A", 1, 65535, 1, 65535), "too large"},
		"pcx short stride":  {pcxDownload("R:A", 1000, 10, 1, 10), "PCX"},
		"glyph":             {"~DBR:T.FNT,N,10,10,8,2,1,X,#0041.2000000.2000000.0.8.10.FF\n", "too large"},
		"glyph without row": {"~DBR:T.FNT,N,10,10,8,2,1,X,#0041.900000000000.0.0.8.10.FF\n", ""},
		"narrow glyph":      {"~DBR:T.FNT,N,10,10,8,2,1,X,#0041.60000000.1.0.8.10.FF\n", "too large"},
		"glyph code":        {"~DBR:T.FNT,N,10,10,8,2,1,X,#FFFFFFFF.8.8.0.8.10.FF\n", ""},
		"many glyphs":       {fonts.String(), "too large"},
		"many downloads":    {stored.String(), "memory is full"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start := time.Now()
			imgs, warnings, err := Render(strings.NewReader(c.zpl+label), Options{})
			took := time.Since(start)
			runtime.ReadMemStats(&after)
			if err != nil || len(imgs) != 1 || !black(imgs[0], 15, 15) {
				t.Fatalf("the label after the download was not drawn: %d images, %v", len(imgs), err)
			}
			if c.warning != "" && !strings.Contains(fmt.Sprint(warnings), c.warning) {
				t.Errorf("warnings %v, want one with %q", warnings, c.warning)
			}
			// Refused downloads are freed again, so a stream of them may
			// allocate more in total than is ever held at once.
			if mb := (after.TotalAlloc - before.TotalAlloc) >> 20; mb > 600 && name != "many downloads" {
				t.Errorf("allocated %d MB", mb)
			}
			if took > 10*time.Second {
				t.Errorf("took %v", took)
			}
		})
	}
}

// Deleting downloads gives their memory back.
func TestDeletedDownloadsFreeMemory(t *testing.T) {
	var b strings.Builder
	for i := range 100 {
		fmt.Fprintf(&b, "~DBR:F%d.FNT,N,10,10,8,2,1,X,#0041.8000.8000.0.8.10.FF\n^XA^IDR:F%d.FNT^FS^XZ\n", i, i)
	}
	_, warnings, err := Render(strings.NewReader(b.String()), Options{LabelWidth: 1, LabelHeight: 1})
	if err != nil || len(warnings) != 0 {
		t.Fatalf("%v, %v", warnings, err)
	}
}

// Ordinary PCX graphics still print.
func TestSmallPCXPrints(t *testing.T) {
	b := make([]byte, 128, 192)
	b[0], b[1], b[3] = 0x0A, 5, 1 // 1 bit, not run-length encoded
	b[8], b[10], b[65], b[66] = 15, 15, 1, 2
	b = append(b, make([]byte, 32)...) // all black
	src := fmt.Sprintf("~DYR:P,A,X,%d,0,%s\n^XA^PW100^LL100^FO10,10^XGR:P.PCX^FS^XZ", len(b), strings.ToUpper(hex.EncodeToString(b)))
	imgs, warnings, err := Render(strings.NewReader(src), Options{})
	if err != nil || len(imgs) != 1 || len(warnings) != 0 {
		t.Fatalf("%d images, %v, %v", len(imgs), warnings, err)
	}
	if !black(imgs[0], 15, 15) || black(imgs[0], 40, 40) {
		t.Error("PCX not drawn where expected")
	}
}
