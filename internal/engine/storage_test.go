package engine

import (
	"fmt"
	"testing"

	"github.com/dchupp/DataMagik-ZPL-To-Image/internal/bitmap"
)

func TestStorageLimit(t *testing.T) {
	s := newStorage()
	big := func() *object { return &object{graphic: bitmap.New(8192, 8192)} } // 8 MiB
	stored := 0
	for i := range 40 {
		if s.put(fmt.Sprintf("G%d", i), "GRF", big()) {
			stored++
		}
	}
	if stored != 32 || s.used != maxStored {
		t.Fatalf("stored %d objects, %d bytes", stored, s.used)
	}
	if !s.put("G0", "GRF", big()) {
		t.Error("replacing an object must not need more room")
	}
	if n := s.transfer("R:G0.GRF", "E:"); n != 0 {
		t.Errorf("copied %d objects past the limit", n)
	}
	s.delete("R:G0.GRF", "GRF")
	if n := s.transfer("R:G1.GRF", "E:"); n != 1 || s.used != maxStored {
		t.Errorf("copied %d objects, %d bytes", n, s.used)
	}
	s.deleteGraphics()
	if s.used != 0 || len(s.objects) != 0 {
		t.Errorf("%d bytes, %d objects left", s.used, len(s.objects))
	}
}
