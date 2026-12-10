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

// wait draws frames at 60 a second for d, as an animating app does.
func (g *swipeRig) wait(d time.Duration) {
	for end := g.now.Add(d); g.now.Before(end); {
		g.now = g.now.Add(16 * time.Millisecond)
		g.frame(nil)
	}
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
	rig.wait(time.Second)
	if rig.s.Offset != 0 || rig.s.Active() {
		t.Errorf("did not spring back: offset %v", rig.s.Offset)
	}
	// A long drag goes through.
	rig.send(pointer.Press, 50, 0)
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

// movingRig moves the swipe's area with its offset, as a sheet's grip
// moves with the sheet, and tells the swipe so through Origin.
type movingRig struct {
	r   input.Router
	s   *Swipe
	now time.Time
}

func (g *movingRig) frame() bool {
	gtx := layout.Context{
		Ops:         new(op.Ops),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(300, 600)),
		Now:         g.now,
		Source:      g.r.Source(),
	}
	done := g.s.Update(gtx, 300)
	top := 300 + int(g.s.Offset) // the panel's top, moved down by the drag
	off := op.Offset(image.Pt(0, top)).Push(gtx.Ops)
	st := clip.Rect{Max: image.Pt(300, 72)}.Push(gtx.Ops)
	g.s.Origin = float32(top)
	g.s.Add(gtx.Ops)
	st.Pop()
	off.Pop()
	g.r.Frame(gtx.Ops)
	return done
}

func (g *movingRig) send(kind pointer.Kind, y float32, dt time.Duration) bool {
	g.now = g.now.Add(dt)
	g.r.Queue(pointer.Event{Kind: kind, Source: pointer.Touch, Position: f32.Pt(100, y), Time: g.now.Sub(time.Unix(0, 0))})
	return g.frame()
}

// The area moves with the finger: the offset still follows the finger one
// to one, smoothly, rather than fighting the area's own movement.
func TestSwipeFollowsOnAMovingArea(t *testing.T) {
	g := &movingRig{s: &Swipe{Axis: gesture.Vertical, Threshold: 0.25, Fling: -1}, now: time.Unix(100, 0)}
	g.frame()
	g.send(pointer.Press, 310, 0)
	for y := float32(310); y <= 370; y += 5 {
		g.send(pointer.Move, y, 8*time.Millisecond)
		if want := y - 310; y-310 >= 8 && abs(g.s.Offset-want) > 0.5 {
			t.Fatalf("finger at +%v, sheet at +%v", want, g.s.Offset)
		}
	}
	// 60 of 300 is a fifth: let go, it springs back and stays.
	if g.send(pointer.Release, 370, 8*time.Millisecond) {
		t.Fatal("a fifth of the height went through")
	}
	for i := 0; i < 60; i++ {
		g.now = g.now.Add(16 * time.Millisecond)
		g.frame()
	}
	if g.s.Offset != 0 {
		t.Fatalf("did not spring back: %v", g.s.Offset)
	}
	// A quick flick of a fifth still springs back: only the distance counts.
	g.send(pointer.Press, 310, 0)
	g.send(pointer.Move, 340, 4*time.Millisecond)
	g.send(pointer.Move, 370, 4*time.Millisecond)
	if g.send(pointer.Release, 370, time.Millisecond) {
		t.Fatal("a fast flick of a fifth went through with Fling off")
	}
	for i := 0; i < 60; i++ {
		g.now = g.now.Add(16 * time.Millisecond)
		g.frame()
	}
	// Past a quarter goes through, from where it was let go.
	g.send(pointer.Press, 310, 0)
	for y := float32(320); y <= 400; y += 10 {
		g.send(pointer.Move, y, 16*time.Millisecond)
	}
	if !g.send(pointer.Release, 400, 16*time.Millisecond) {
		t.Fatal("90 of 300 (30%) did not go through")
	}
	if g.s.Done < 0.29 || g.s.Done > 0.31 {
		t.Errorf("Done = %v, want 0.3", g.s.Done)
	}
}

// A tap, even one that wobbles a little, goes to what is under the swipe's
// area: the swipe takes the finger only past its slop.
func TestSwipeLetsTapsThrough(t *testing.T) {
	var clicked int
	var btn gesture.Click
	var r input.Router
	s := &Swipe{Axis: gesture.Vertical}
	now := time.Unix(100, 0)
	frame := func() {
		gtx := layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(300, 600)), Now: now, Source: r.Source()}
		for {
			e, ok := btn.Update(gtx.Source)
			if !ok {
				break
			}
			if e.Kind == gesture.KindClick {
				clicked++
			}
		}
		s.Update(gtx, 600)
		b := clip.Rect{Min: image.Pt(250, 0), Max: image.Pt(300, 50)}.Push(gtx.Ops)
		btn.Add(gtx.Ops)
		b.Pop()
		a := clip.Rect{Max: image.Pt(300, 72)}.Push(gtx.Ops)
		s.Add(gtx.Ops)
		a.Pop()
		r.Frame(gtx.Ops)
	}
	send := func(kind pointer.Kind, x, y float32) {
		now = now.Add(16 * time.Millisecond)
		r.Queue(pointer.Event{Kind: kind, Source: pointer.Touch, Position: f32.Pt(x, y)})
		frame()
	}
	frame()
	send(pointer.Press, 275, 20)
	send(pointer.Move, 276, 25) // a finger's wobble: 5 down, 1 across
	send(pointer.Release, 276, 25)
	if clicked != 1 {
		t.Fatalf("the tap under the swipe clicked %d times", clicked)
	}
	if s.Offset != 0 || s.Dragging() {
		t.Errorf("the wobble moved the swipe: %v", s.Offset)
	}
}

// The speed is the finger's over its last moments: a finger that rests
// before letting go isn't a flick.
func TestSwipeSpeedRests(t *testing.T) {
	rig := &swipeRig{s: &Swipe{Axis: gesture.Vertical}, now: time.Unix(100, 0)}
	rig.frame(t)
	rig.send(pointer.Press, 50, 0)
	rig.frame(t)
	for y := float32(60); y <= 150; y += 10 {
		rig.send(pointer.Move, y, 5*time.Millisecond) // 2000 px/s
		rig.frame(t)
	}
	rig.send(pointer.Release, 150, 300*time.Millisecond) // resting first
	if rig.frame(t) {
		t.Fatal("a drag that rested went through as a flick")
	}
	if rig.s.Speed != 0 {
		t.Errorf("speed %v after resting", rig.s.Speed)
	}
}
