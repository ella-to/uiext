package qr

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestEncode(t *testing.T) {
	m, err := Encode("https://example.com/invite/abc", M)
	if err != nil {
		t.Fatal(err)
	}
	if n := m.Size(); n < 21 || (n-21)%4 != 0 {
		t.Errorf("size %d is not a QR version's", n)
	}
	// The finder pattern: the top-left corner module is dark.
	if !m[0][0] || !m[0][6] || m[1][1] {
		t.Error("no finder pattern at the top left")
	}
	h, _ := Encode("https://example.com/invite/abc", H)
	if h.Size() < m.Size() {
		t.Error("higher correction cannot be smaller")
	}
}

func TestLayoutSnapsToModules(t *testing.T) {
	m, _ := Encode("hi", L)
	gtx := layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1}, Constraints: layout.Exact(image.Pt(200, 300))}
	s := New(m)
	d := s.Layout(gtx)
	if d.Size.X != d.Size.Y || d.Size.X > 200 || d.Size.X%(m.Size()+2*s.Quiet) != 0 {
		t.Errorf("size %v not a whole number of modules within 200", d.Size)
	}
}
