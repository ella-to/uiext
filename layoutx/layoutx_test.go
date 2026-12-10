package layoutx

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
)

func ctx(w, h int, dir system.TextDirection) layout.Context {
	return layout.Context{
		Ops:         new(op.Ops),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(w, h)),
		Locale:      system.Locale{Direction: dir},
		Now:         time.Unix(1, 0),
	}
}

// box is a size×size widget that takes pointer presses for tag.
func box(tag event.Tag, size int) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		sz := image.Pt(size, size)
		defer clip.Rect{Max: sz}.Push(gtx.Ops).Pop()
		event.Op(gtx.Ops, tag)
		return layout.Dimensions{Size: sz}
	}
}

// hit reports which of tags takes a press at p.
func hit(t *testing.T, ops *op.Ops, p image.Point, tags ...event.Tag) event.Tag {
	t.Helper()
	var r input.Router
	for _, tag := range tags { // register interest
		r.Event(pointer.Filter{Target: tag, Kinds: pointer.Press})
	}
	r.Frame(ops)
	r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(float32(p.X), float32(p.Y))})
	for _, tag := range tags {
		for {
			ev, ok := r.Event(pointer.Filter{Target: tag, Kinds: pointer.Press})
			if !ok {
				break
			}
			if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Press {
				return tag
			}
		}
	}
	return nil
}

func TestRowMirrors(t *testing.T) {
	a, b := new(int), new(int)
	// LTR: a then b from the left edge.
	gtx := ctx(100, 10, system.LTR)
	Row{}.Layout(gtx, layout.Rigid(box(a, 10)), layout.Rigid(box(b, 10)))
	if hit(t, gtx.Ops, image.Pt(5, 5), a, b) != a || hit(t, gtx.Ops, image.Pt(15, 5), a, b) != b {
		t.Error("LTR row: want a then b from the left")
	}
	// RTL: a then b from the right edge.
	gtx = ctx(100, 10, system.RTL)
	Row{}.Layout(gtx, layout.Rigid(box(a, 10)), layout.Rigid(box(b, 10)))
	if hit(t, gtx.Ops, image.Pt(95, 5), a, b) != a || hit(t, gtx.Ops, image.Pt(85, 5), a, b) != b {
		t.Error("RTL row: want a then b from the right")
	}
	// RTL with SpaceStart: the space is at the reading start (right).
	gtx = ctx(100, 10, system.RTL)
	Row{Spacing: layout.SpaceStart}.Layout(gtx, layout.Rigid(box(a, 10)))
	if hit(t, gtx.Ops, image.Pt(5, 5), a) != a {
		t.Error("RTL SpaceStart: the child should sit at the left edge")
	}
}

func TestColumnStartHugsReadingStart(t *testing.T) {
	a := new(int)
	gtx := ctx(100, 100, system.RTL)
	Column(gtx, box(a, 10))
	if hit(t, gtx.Ops, image.Pt(95, 5), a) != a {
		t.Error("RTL column: a start-aligned child should hug the right")
	}
}

func TestInsetAndDirection(t *testing.T) {
	gtx := ctx(10, 10, system.RTL)
	in := Inset{Start: 4, End: 9}.Resolve(gtx)
	if in.Left != 9 || in.Right != 4 {
		t.Errorf("RTL inset: %+v", in)
	}
	if TopEnd.Resolve(gtx) != layout.NW || Start.Resolve(gtx) != layout.E {
		t.Error("RTL directions not mirrored")
	}
	gtx.Locale.Direction = system.LTR
	if TopEnd.Resolve(gtx) != layout.NE {
		t.Error("LTR TopEnd should be NE")
	}
}

func TestWrap(t *testing.T) {
	gtx := ctx(25, 100, system.LTR)
	gtx.Constraints.Min = image.Point{}
	ws := []layout.Widget{box(new(int), 10), box(new(int), 10), box(new(int), 10)}
	d := Wrap{Gap: 2}.Layout(gtx, ws...)
	if d.Size != image.Pt(22, 22) {
		t.Errorf("wrap size %v, want 22x22 (two rows)", d.Size)
	}
	d = Wrap{Gap: 2, MaxRows: 1}.Layout(gtx, ws...)
	if d.Size.Y != 10 {
		t.Errorf("MaxRows: height %d", d.Size.Y)
	}
}

func TestSizeClass(t *testing.T) {
	b := DefaultBreakpoints
	if b.Class(390) != Compact || b.Class(700) != Medium || b.Class(1200) != Expanded {
		t.Error("size classes")
	}
}

func TestKeyboard(t *testing.T) {
	var k Keyboard
	gtx := ctx(400, 800, system.LTR)
	k.Update(gtx, SafeArea{Bottom: 34})
	if k.Up {
		t.Fatal("home indicator is not a keyboard")
	}
	gtx = ctx(400, 500, system.LTR) // iOS: the window shrank
	if s := k.Update(gtx, SafeArea{Bottom: 34}); !k.Up || s.Bottom != 0 {
		t.Errorf("iOS keyboard not seen: up=%v safe=%+v", k.Up, s)
	}
	gtx = ctx(400, 800, system.LTR)
	k.Update(gtx, SafeArea{Bottom: 300}) // Android
	if !k.Up {
		t.Error("Android keyboard not seen")
	}
}

func TestRowCentresInFixedHeight(t *testing.T) {
	a := new(int)
	gtx := ctx(100, 40, system.LTR) // exact 100×40: a fixed-height bar
	d := Row{Alignment: layout.Middle}.Layout(gtx, layout.Rigid(box(a, 10)))
	if d.Size.Y != 40 {
		t.Errorf("row height %d, want the bar's 40", d.Size.Y)
	}
	if hit(t, gtx.Ops, image.Pt(5, 20), a) != a || hit(t, gtx.Ops, image.Pt(5, 5), a) == a {
		t.Error("the child is not centred vertically")
	}
}

// In a column as wide as the screen, a narrow child is still centred.
func TestCenteredNarrowChild(t *testing.T) {
	a := new(int)
	gtx := ctx(100, 100, system.LTR)
	gtx.Constraints.Min.Y = 0
	// Like a link: it takes the width it is given as its least.
	grow := func(gtx layout.Context) layout.Dimensions {
		sz := image.Pt(max(10, gtx.Constraints.Min.X), 10)
		defer clip.Rect{Max: sz}.Push(gtx.Ops).Pop()
		event.Op(gtx.Ops, a)
		return layout.Dimensions{Size: sz}
	}
	Centered(gtx, grow)
	if hit(t, gtx.Ops, image.Pt(50, 5), a) != a || hit(t, gtx.Ops, image.Pt(5, 5), a) == a {
		t.Error("the narrow child is not centred")
	}
}
