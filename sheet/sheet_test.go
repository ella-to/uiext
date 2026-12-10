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

func (g *rig) wait(d time.Duration) {
	g.now = g.now.Add(d)
	g.frame()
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
