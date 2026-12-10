package sheet

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

type rig struct {
	r   input.Router
	now time.Time
	th  *theme.Theme
	s   *Sheet
}

func (g *rig) frame() {
	gtx := layout.Context{
		Ops:         new(op.Ops),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(400, 800)),
		Now:         g.now,
		Source:      g.r.Source(),
	}
	row := func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 200)}
	}
	g.s.Layout(gtx, g.th, layoutx.SafeArea{}, row)
	g.r.Frame(gtx.Ops)
}

// wait draws frames at 60 a second for d, as an animating app does.
func (g *rig) wait(d time.Duration) {
	for end := g.now.Add(d); g.now.Before(end); {
		g.now = g.now.Add(16 * time.Millisecond)
		g.frame()
	}
}

func (g *rig) send(kind pointer.Kind, x, y float32) {
	g.now = g.now.Add(16 * time.Millisecond)
	g.r.Queue(pointer.Event{Kind: kind, Source: pointer.Touch, Position: f32.Pt(x, y)})
	g.frame()
}

func newRig(p Presentation) *rig {
	g := &rig{now: time.Unix(100, 0), th: theme.New(theme.AuroraDark()), s: &Sheet{Presentation: p, Title: "T"}}
	g.s.Open(g.now)
	g.frame()
	g.wait(time.Second)
	return g
}

func TestScrimCloses(t *testing.T) {
	g := newRig(Bottom)
	if !g.s.IsOpen() {
		t.Fatal("not open")
	}
	// The panel is at the bottom; tap the scrim at the top.
	g.send(pointer.Press, 200, 50)
	g.send(pointer.Release, 200, 50)
	if !g.s.Closed() || g.s.IsOpen() {
		t.Fatal("scrim tap did not close")
	}
	g.wait(time.Second)
	if g.s.Visible() {
		t.Error("still visible after the close animation")
	}
}

func TestPanelTapKeepsOpen(t *testing.T) {
	g := newRig(Bottom)
	g.send(pointer.Press, 200, 700)
	g.send(pointer.Release, 200, 700)
	if !g.s.IsOpen() {
		t.Error("a tap on the panel closed it")
	}
}

func TestDragDismiss(t *testing.T) {
	g := newRig(Bottom)
	// The panel is about 300 high; its top is near y=500. Drag its grip down.
	top := float32(800 - 300)
	g.send(pointer.Press, 200, top+10)
	for y := top + 10; y < top+200; y += 20 {
		g.send(pointer.Move, 200, y)
	}
	g.send(pointer.Release, 200, top+200)
	if g.s.IsOpen() {
		t.Error("a long drag down did not dismiss")
	}
}

func TestPersistent(t *testing.T) {
	g := newRig(Dialog)
	g.s.Persistent = true
	g.send(pointer.Press, 5, 5)
	g.send(pointer.Release, 5, 5)
	if !g.s.IsOpen() {
		t.Error("a persistent sheet closed on a scrim tap")
	}
	g.s.Close(g.now)
	g.wait(time.Second)
	if g.s.Visible() {
		t.Error("Close did not close a persistent sheet")
	}
}

func newDetentRig(detents []Detent) *rig {
	g := &rig{now: time.Unix(100, 0), th: theme.New(theme.AuroraDark()), s: &Sheet{Presentation: Bottom, Title: "T", Detents: detents, Modeless: true}}
	g.s.Open(g.now)
	g.frame()
	g.wait(time.Second)
	return g
}

// drag drags the grip from y by dy over n frames, then lets go.
func (g *rig) drag(y, dy float32, n int, frame time.Duration) {
	g.send(pointer.Press, 200, y)
	for i := 1; i <= n; i++ {
		g.now = g.now.Add(frame)
		g.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Touch, Position: f32.Pt(200, y+dy*float32(i)/float32(n))})
		g.frame()
	}
	g.send(pointer.Release, 200, y+dy)
	g.wait(2 * time.Second)
}

func TestDetentsSnap(t *testing.T) {
	g := newDetentRig(HalfFull) // the window is 800 high: sheets at most 736
	if g.s.Detent() != 0 {
		t.Fatal("opens at the initial detent")
	}
	top := float32(800 - 368) // half of 736
	g.drag(top+10, -300, 10, 40*time.Millisecond)
	if g.s.Detent() != 1 {
		t.Fatalf("dragged up toward full: detent %d", g.s.Detent())
	}
	h := g.s.det.spring.Value()
	if h < 730 || h > 740 {
		t.Errorf("settled at %v, want the full height 736", h)
	}
	// A quick flick down from full goes past half but not out: it rests at half.
	g.drag(800-736+10, 150, 3, 16*time.Millisecond)
	if g.s.Detent() != 0 || !g.s.IsOpen() {
		t.Errorf("flick down from full: detent %d, open %v", g.s.Detent(), g.s.IsOpen())
	}
	// Pulled well below the lowest, it closes.
	g.drag(top+10, 330, 10, 40*time.Millisecond)
	if g.s.IsOpen() || !g.s.Closed() {
		t.Error("pulled below the lowest detent, the sheet did not close")
	}
}

func TestFrozen(t *testing.T) {
	g := newDetentRig(HalfFull)
	g.s.Modeless = false
	g.s.Freeze()
	top := float32(800 - 368)
	g.drag(top+10, -300, 10, 40*time.Millisecond)
	if g.s.Detent() != 0 {
		t.Error("a frozen sheet moved")
	}
	g.send(pointer.Press, 200, 50)
	g.send(pointer.Release, 200, 50)
	if !g.s.IsOpen() {
		t.Error("a frozen sheet closed on a scrim tap")
	}
	g.s.Unfreeze()
	g.wait(100 * time.Millisecond) // the grip comes back with the next frame
	g.drag(top+10, -300, 10, 40*time.Millisecond)
	if g.s.Detent() != 1 {
		t.Error("unfrozen, the sheet did not move")
	}
}

// The close button closes the sheet, even when the finger wobbles a
// little on it, as fingers do: the drag on the grip doesn't take a tap.
func TestCloseButtonWithAWobble(t *testing.T) {
	g := newRig(Bottom)
	top := g.s.swipe.Origin // the panel's top on the screen
	size := float32(g.th.Feel.SmallControl)
	x, y := 400-12-size/2, top+18+4+size/2 // the button: after the grabber, at the end
	g.send(pointer.Press, x, y)
	g.send(pointer.Move, x+1, y+4)
	g.send(pointer.Release, x+1, y+4)
	if g.s.IsOpen() || !g.s.Closed() {
		t.Fatal("the close button did not close the sheet")
	}
}

// Dragged down less than a quarter of its height, the sheet springs back
// and stays; more than a quarter, it closes. Fast or slow doesn't matter.
func TestDragQuarter(t *testing.T) {
	for _, c := range []struct {
		share  float32
		closes bool
	}{{0.20, false}, {0.30, true}} {
		g := newRig(Bottom)
		top := g.s.swipe.Origin
		height := 800 - top
		g.send(pointer.Press, 100, top+10)
		steps := 4 // quick: a flick
		for i := 1; i <= steps; i++ {
			g.send(pointer.Move, 100, top+10+height*c.share*float32(i)/float32(steps))
		}
		g.send(pointer.Release, 100, top+10+height*c.share)
		g.wait(time.Second)
		if open := g.s.IsOpen(); open == c.closes {
			t.Errorf("dragged %v%% of its height: open %v", c.share*100, open)
		}
		if !c.closes && g.s.swipe.Offset != 0 {
			t.Errorf("did not spring back to its place: offset %v", g.s.swipe.Offset)
		}
	}
}

// A sheet animates while it rises, turns a page and falls, and rests
// in between.
func TestSheetAnimating(t *testing.T) {
	g := &rig{now: time.Unix(100, 0), th: theme.New(theme.AuroraDark()), s: &Sheet{Presentation: Bottom}}
	g.s.Open(g.now)
	g.frame()
	if !g.s.Animating(g.now.Add(100 * time.Millisecond)) {
		t.Error("not animating while it rises")
	}
	g.wait(time.Second)
	if g.s.Animating(g.now) {
		t.Error("animating at rest")
	}
	g.s.Push(g.now)
	if !g.s.Animating(g.now.Add(100 * time.Millisecond)) {
		t.Error("not animating while a page turns")
	}
	g.wait(time.Second)
	g.s.Close(g.now)
	if !g.s.Animating(g.now.Add(100*time.Millisecond)) || g.s.Animating(g.now.Add(time.Second)) {
		t.Error("closing should animate for its time")
	}
}

// A nested page goes back rather than closing: a tap outside and the
// close button report WentBack and leave the sheet open.
func TestNestedGoesBack(t *testing.T) {
	g := newRig(Bottom)
	g.s.Nested = true
	g.send(pointer.Press, 200, 50)
	g.send(pointer.Release, 200, 50)
	if !g.s.WentBack() || !g.s.IsOpen() || g.s.Closed() {
		t.Fatal("a tap outside a nested page should go back, not close")
	}
	if g.s.WentBack() {
		t.Error("WentBack reported twice")
	}
	g.s.Nested = false
	g.send(pointer.Press, 200, 50)
	g.send(pointer.Release, 200, 50)
	if !g.s.Closed() {
		t.Error("the first page should close")
	}
}

// Pages slide: Push starts a transition that ends on its own, and the
// sheet takes no taps meanwhile.
func TestPagesTurn(t *testing.T) {
	g := newRig(Bottom)
	g.s.Push(g.now)
	g.now = g.now.Add(16 * time.Millisecond)
	g.frame()
	if !g.s.pageT.Running(g.now) || !g.s.pageT.HasOut {
		t.Fatal("Push did not slide the page in over the last one")
	}
	g.send(pointer.Press, 200, 50) // the scrim, mid-slide
	g.send(pointer.Release, 200, 50)
	g.wait(time.Second)
	if g.s.pageT.Kind != 0 {
		t.Error("the slide never ended")
	}
	g.s.Pop(g.now)
	g.wait(time.Second)
	if !g.s.IsOpen() || g.s.pageT.Kind != 0 {
		t.Error("Pop did not settle")
	}
}

// A closing sheet falls away as it last looked, at its height, with no
// rows given.
func TestClosingNeedsNoRows(t *testing.T) {
	g := newRig(Bottom)
	h := g.s.lastH
	g.s.Close(g.now)
	if !g.s.hasSnap {
		t.Fatal("no snapshot to fall away with")
	}
	for i := 0; i < 10; i++ {
		g.now = g.now.Add(16 * time.Millisecond)
		gtx := layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(400, 800)), Now: g.now, Source: g.r.Source()}
		g.s.Layout(gtx, g.th, layoutx.SafeArea{})
		if g.s.Visible() && g.s.lastH != h {
			t.Fatalf("the height went from %d to %d as it fell", h, g.s.lastH)
		}
	}
	g.wait(time.Second)
	if g.s.Visible() || g.s.hasSnap {
		t.Error("still visible, or still holding its snapshot")
	}
}

// Let go after a drag down, a sheet falls from where the finger left it:
// the frame it is let go is drawn there, not back at the top (a flash of
// the open sheet), and it only goes down from there.
func TestDragDismissNoFlash(t *testing.T) {
	for _, p := range []Presentation{Bottom, Card} {
		g := newRig(p)
		top := g.s.swipe.Origin
		height := 800 - top
		g.send(pointer.Press, 200, top+10)
		for i := 1; i <= 8; i++ {
			g.send(pointer.Move, 200, top+10+height*0.4*float32(i)/8)
		}
		down := func() float32 { return (1-g.s.visCache)*height + g.s.swipe.Offset }
		before := down()
		g.send(pointer.Release, 200, top+10+height*0.4)
		if g.s.IsOpen() {
			t.Fatalf("%v: not dismissed", p)
		}
		at := down()
		if at < before-2 {
			t.Fatalf("%v: let go %.0f px down, the next frame drew it %.0f px down", p, before, at)
		}
		for i := 0; i < 30 && g.s.Visible(); i++ {
			g.now = g.now.Add(16 * time.Millisecond)
			g.frame()
			if d := down(); g.s.Visible() && d < at-1 {
				t.Fatalf("%v: went back up while falling (%.0f px after %.0f px)", p, d, at)
			} else {
				at = d
			}
		}
	}
}
