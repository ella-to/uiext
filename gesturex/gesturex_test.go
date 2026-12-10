package gesturex

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/gesture"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
)

// swipeRig runs a Swipe over a 300×600 area with a router.
type swipeRig struct {
	r   input.Router
	s   *Swipe
	now time.Time
}

func (g *swipeRig) frame(_ *testing.T) bool {
	gtx := layout.Context{
		Ops:         new(op.Ops),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(300, 600)),
		Now:         g.now,
		Source:      g.r.Source(),
	}
	done := g.s.Update(gtx, 600)
	st := clip.Rect{Max: image.Pt(300, 600)}.Push(gtx.Ops)
	g.s.Add(gtx.Ops)
	st.Pop()
	g.r.Frame(gtx.Ops)
	return done
}

func (g *swipeRig) send(kind pointer.Kind, y float32, dt time.Duration) {
	g.now = g.now.Add(dt)
	g.r.Queue(pointer.Event{Kind: kind, Source: pointer.Touch, Position: f32.Pt(100, y), Time: g.now.Sub(time.Unix(0, 0))})
}

func TestSwipeThroughAndBack(t *testing.T) {
	rig := &swipeRig{s: &Swipe{Axis: gesture.Vertical}, now: time.Unix(100, 0)}
	rig.frame(t)
	// A slow, short drag springs back.
	rig.send(pointer.Press, 50, 0)
	rig.frame(t)
	rig.send(pointer.Move, 150, 500*time.Millisecond)
	rig.frame(t)
	if rig.s.Offset < 90 {
		t.Fatalf("offset %v after dragging 100px", rig.s.Offset)
	}
	rig.send(pointer.Release, 150, 500*time.Millisecond)
	if rig.frame(t) {
		t.Fatal("a short slow swipe went through")
	}
	rig.now = rig.now.Add(time.Second)
	rig.frame(t)
	if rig.s.Offset != 0 || rig.s.Active() {
		t.Errorf("did not spring back: offset %v", rig.s.Offset)
	}
	// A long drag goes through.
	rig.send(pointer.Press, 50, time.Second)
	rig.frame(t)
	rig.send(pointer.Move, 400, time.Second)
	rig.frame(t)
	rig.send(pointer.Release, 400, time.Second)
	if !rig.frame(t) {
		t.Fatal("a swipe past a third did not go through")
	}
	if rig.s.Done < 0.5 || rig.s.Done > 0.6 {
		t.Errorf("Done = %v, want about 350/600", rig.s.Done)
	}
}

func TestSwipeIgnoresWrongDirection(t *testing.T) {
	rig := &swipeRig{s: &Swipe{Axis: gesture.Vertical}, now: time.Unix(100, 0)}
	rig.frame(t)
	rig.send(pointer.Press, 400, 0)
	rig.frame(t)
	rig.send(pointer.Move, 100, 100*time.Millisecond)
	rig.frame(t)
	if rig.s.Offset != 0 {
		t.Errorf("an upward drag moved a downward swipe: %v", rig.s.Offset)
	}
}

func TestConfirm(t *testing.T) {
	var c Confirm
	now := time.Unix(100, 0)
	if c.Tap("del", now) {
		t.Fatal("first tap confirmed")
	}
	if c.Label("del", now, "Delete", "Tap again") != "Tap again" {
		t.Error("armed label")
	}
	if !c.Tap("del", now.Add(time.Second)) {
		t.Fatal("second tap did not confirm")
	}
	c.Tap("del", now)
	if c.Tap("del", now.Add(5*time.Second)) {
		t.Error("confirmed after the window")
	}
}

func TestKeepVisible(t *testing.T) {
	var l layout.List
	l.Position = layout.Position{First: 0, Count: 5, OffsetLast: -10}
	last := -1
	if KeepVisible(&l, 2, true, &last) {
		t.Error("child in view scrolled")
	}
	if !KeepVisible(&l, 4, true, &last) || l.Position.First != 4 {
		t.Error("partly hidden last child not scrolled to")
	}
	if KeepVisible(&l, 4, true, &last) {
		t.Error("scrolled twice for the same child")
	}
	if KeepVisible(&l, 1, false, &last) || last != -1 {
		t.Error("no keyboard: nothing to keep visible")
	}
}
