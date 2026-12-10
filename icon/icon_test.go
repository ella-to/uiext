package icon

import (
	"image"
	"image/color"
	"math"
	"testing"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestBuiltinParse(t *testing.T) {
	if len(Builtin) < 80 {
		t.Errorf("only %d built-in icons", len(Builtin))
	}
	for name, ic := range Builtin {
		v := ic.(*Vector)
		if s := v.parsed(); v.err != nil || len(s) == 0 {
			t.Errorf("%s: %v (%d shapes)", name, v.err, len(s))
		}
	}
}

func TestLayoutDraws(t *testing.T) {
	gtx := layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 2, PxPerSp: 2}}
	for name, ic := range Builtin {
		d := ic.Layout(gtx, 24, color.NRGBA{A: 255})
		if d.Size != image.Pt(48, 48) {
			t.Errorf("%s: size %v", name, d.Size)
		}
	}
}

func near(a, b f32.Point) bool {
	return math.Abs(float64(a.X-b.X)) < 1e-3 && math.Abs(float64(a.Y-b.Y)) < 1e-3
}

func TestPathCommands(t *testing.T) {
	subs, err := parsePath("M1 2 3 4h2v-1l1 1zm1 1")
	if err != nil {
		t.Fatal(err)
	}
	if len(subs) != 2 || !subs[0].closed || len(subs[0].segs) != 4 {
		t.Fatalf("subpaths: %+v", subs)
	}
	// Implicit lineto after M, then relative h/v/l.
	want := []f32.Point{f32.Pt(3, 4), f32.Pt(5, 4), f32.Pt(5, 3), f32.Pt(6, 4)}
	for i, w := range want {
		if !near(subs[0].segs[i].to, w) {
			t.Errorf("seg %d to %v, want %v", i, subs[0].segs[i].to, w)
		}
	}
	// After z, a relative m starts at the closed subpath's start.
	if !near(subs[1].start, f32.Pt(2, 3)) {
		t.Errorf("second subpath starts at %v", subs[1].start)
	}
}

func TestCompactArcFlags(t *testing.T) {
	// "a1 1 0 011 1": flags 0 and 1 run into the next number.
	subs, err := parsePath("M0 0a1 1 0 011 1")
	if err != nil {
		t.Fatal(err)
	}
	segs := subs[0].segs
	if end := segs[len(segs)-1].to; !near(end, f32.Pt(1, 1)) {
		t.Errorf("arc ends at %v, want (1,1)", end)
	}
}

func TestQuadratic(t *testing.T) {
	subs, err := parsePath("M0 0Q5 10 10 0T20 0")
	if err != nil {
		t.Fatal(err)
	}
	segs := subs[0].segs
	if len(segs) != 2 || !segs[0].cubic || !near(segs[1].to, f32.Pt(20, 0)) {
		t.Fatalf("quadratics: %+v", segs)
	}
	// T reflects the control point: (15,-10), so its cubic c1 is below.
	if segs[1].c1.Y >= 0 {
		t.Errorf("T did not reflect the control point: %+v", segs[1])
	}
}

func TestNumbers(t *testing.T) {
	sc := scanner{s: "-1.5.5e1,3"}
	var got []float32
	for {
		v, ok := sc.number()
		if !ok {
			break
		}
		got = append(got, v)
	}
	if len(got) != 3 || got[0] != -1.5 || got[1] != 5 || got[2] != 3 {
		t.Errorf("numbers %v", got)
	}
}

func TestElements(t *testing.T) {
	v, err := Parse("x", `<line x1="1" y1="1" x2="5" y2="5"/><polygon points="0,0 4,0 4,4"/><ellipse cx="5" cy="5" rx="3" ry="2" fill="currentColor"/>`)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.shapes) != 3 || !v.shapes[1].subs[0].closed || !v.shapes[2].fill {
		t.Errorf("shapes: %+v", v.shapes)
	}
	if _, err := Parse("bad", `<path d="M0 0 L"/>`); err == nil {
		t.Error("truncated path accepted")
	}
	if _, err := Parse("bad", `hello`); err == nil {
		t.Error("markup without shapes accepted")
	}
}

type fakeSymbols struct{ calls int }

func (f *fakeSymbols) Symbol(name string, px int) ([]byte, bool) {
	f.calls++
	if name != "magnifyingglass" {
		return nil, false
	}
	return make([]byte, px*px), true
}

func TestSymbols(t *testing.T) {
	f := &fakeSymbols{}
	SetSymbols(f)
	defer SetSymbols(nil)
	gtx := layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1}}
	Search.Layout(gtx, 20, color.NRGBA{A: 255})
	Search.Layout(gtx, 20, color.NRGBA{A: 255})
	Back.Layout(gtx, 20, color.NRGBA{A: 255})
	if f.calls != 2 {
		t.Errorf("provider asked %d times, want 2 (cached per name and size)", f.calls)
	}
}
