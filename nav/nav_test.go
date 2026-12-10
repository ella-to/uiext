package nav

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"

	"ella.to/uiext/icon"
	"ella.to/uiext/theme"
)

type rig struct {
	r   input.Router
	now time.Time
	dir system.TextDirection
}

func (g *rig) frame(w func(gtx layout.Context)) {
	gtx := layout.Context{
		Ops:         new(op.Ops),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(400, 800)),
		Now:         g.now,
		Source:      g.r.Source(),
		Locale:      system.Locale{Direction: g.dir},
	}
	w(gtx)
	g.r.Frame(gtx.Ops)
}

func page(n *int) Page {
	return PageFunc(func(gtx layout.Context) layout.Dimensions {
		*n++
		return layout.Dimensions{Size: gtx.Constraints.Max}
	})
}

func TestStackPushPop(t *testing.T) {
	var s Stack
	var a, b int
	g := &rig{now: time.Unix(10, 0)}
	s.Reset(page(&a))
	g.frame(func(gtx layout.Context) { s.Layout(gtx) })
	s.Push(page(&b))
	if s.Len() != 2 || !s.CanPop() {
		t.Fatal("push did not add a page")
	}
	g.frame(func(gtx layout.Context) { s.Layout(gtx) })
	if !s.Animating(g.now) {
		t.Error("push did not start a transition")
	}
	g.now = g.now.Add(time.Second)
	g.frame(func(gtx layout.Context) { s.Layout(gtx) })
	if s.Animating(g.now) {
		t.Error("transition did not end")
	}
	if !s.Pop() || s.Len() != 1 || s.Pop() {
		t.Error("pop: back to one page, then nothing to pop")
	}
}

func TestSwipeBack(t *testing.T) {
	for _, dir := range []system.TextDirection{system.LTR, system.RTL} {
		var s Stack
		var a, b int
		s.SwipeBack = true
		g := &rig{now: time.Unix(10, 0), dir: dir}
		s.Reset(page(&a))
		s.Push(page(&b))
		draw := func(gtx layout.Context) { s.Layout(gtx) }
		g.frame(draw)
		g.now = g.now.Add(time.Second)
		g.frame(draw)
		// From the leading edge toward the trailing one.
		x0, step := float32(5), float32(40)
		if dir == system.RTL {
			x0, step = 395, -40
		}
		send := func(k pointer.Kind, x float32) {
			g.now = g.now.Add(16 * time.Millisecond)
			g.r.Queue(pointer.Event{Kind: k, Source: pointer.Touch, Position: f32.Pt(x, 400)})
			g.frame(draw)
		}
		send(pointer.Press, x0)
		for i := 1; i <= 6; i++ {
			send(pointer.Move, x0+step*float32(i))
		}
		send(pointer.Release, x0+step*6)
		if s.Len() != 1 {
			t.Errorf("%v: a swipe past a third of the width did not pop", dir)
		}
	}
}

func TestTabs(t *testing.T) {
	th := theme.New(theme.AuroraDark())
	tabs := &Tabs{Items: []Item{{Icon: icon.Home, Label: "Home"}, {Icon: icon.Settings, Label: "Settings"}}}
	g := &rig{now: time.Unix(10, 0)}
	draw := func(gtx layout.Context) {
		tabs.Update(gtx)
		TabBar(th, tabs).Layout(gtx)
	}
	g.frame(draw)
	g.r.Queue(
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(300, 780)},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(300, 780)},
	)
	changed := false
	g.frame(func(gtx layout.Context) {
		changed = tabs.Update(gtx)
		TabBar(th, tabs).Layout(gtx)
	})
	if !changed || tabs.Selected != 1 || tabs.Reselected() {
		t.Errorf("tap on the second tab: changed=%v selected=%d", changed, tabs.Selected)
	}
	// Tapped again: no change, but reselected.
	g.r.Queue(
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(300, 780)},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(300, 780)},
	)
	g.frame(func(gtx layout.Context) {
		changed = tabs.Update(gtx)
		TabBar(th, tabs).Layout(gtx)
	})
	if changed || !tabs.Reselected() || tabs.Reselected() {
		t.Error("a second tap on the tab should be reported once as reselected")
	}
}

// A tap in the swipe's edge strip still reaches the page: a Back button
// sits there.
func TestEdgeTapReachesPage(t *testing.T) {
	var s Stack
	var back widget.Clickable
	s.SwipeBack = true
	g := &rig{now: time.Unix(10, 0)}
	var a int
	s.Reset(page(&a))
	s.Push(PageFunc(func(gtx layout.Context) layout.Dimensions {
		return back.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: gtx.Constraints.Max} })
	}))
	draw := func(gtx layout.Context) { s.Layout(gtx) }
	g.frame(draw)
	g.now = g.now.Add(time.Second)
	g.frame(draw)
	g.r.Queue(
		pointer.Event{Kind: pointer.Press, Source: pointer.Touch, Position: f32.Pt(5, 400)},
		pointer.Event{Kind: pointer.Release, Source: pointer.Touch, Position: f32.Pt(5, 400)},
	)
	clicked := false
	g.frame(func(gtx layout.Context) {
		clicked = back.Clicked(gtx)
		s.Layout(gtx)
	})
	if !clicked {
		t.Error("a tap on the edge did not reach the page")
	}
}

// A disabled action takes no taps.
func TestTabBarActionDisabled(t *testing.T) {
	th := theme.New(theme.PaperLight())
	var add widget.Clickable
	tabs := &Tabs{Items: []Item{{Icon: icon.Home, Label: "Home"}, {Icon: icon.Settings, Label: "Settings"}}, Action: &add, ActionDisabled: true}
	g := &rig{now: time.Unix(10, 0)}
	draw := func(gtx layout.Context) {
		bar := TabBar(th, tabs)
		bar.ActionIcon = icon.Plus
		bar.Layout(gtx)
	}
	g.frame(draw)
	g.r.Queue(
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(200, 769)},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(200, 769)},
	)
	clicked := false
	g.frame(func(gtx layout.Context) { clicked = add.Clicked(gtx); draw(gtx) })
	if clicked {
		t.Error("a disabled action was tapped")
	}
	tabs.ActionDisabled = false
	g.frame(draw)
	g.r.Queue(
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(200, 769)},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(200, 769)},
	)
	g.frame(func(gtx layout.Context) { clicked = add.Clicked(gtx); draw(gtx) })
	if !clicked {
		t.Error("the action, enabled again, took no tap")
	}
}

// The sidebar's footer sits at the bottom, however few the destinations.
func TestSidebarFooterAtBottom(t *testing.T) {
	th := theme.New(theme.PaperLight())
	tabs := &Tabs{Items: []Item{{Icon: icon.Home, Label: "Home"}}}
	var foot widget.Clickable
	g := &rig{now: time.Unix(10, 0)}
	draw := func(gtx layout.Context) {
		sb := Sidebar(th, tabs)
		sb.Footer = func(gtx layout.Context) layout.Dimensions {
			return foot.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: image.Pt(100, 40)} })
		}
		sb.Layout(gtx)
	}
	g.frame(draw)
	g.r.Queue(
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(50, 800-18-20)},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(50, 800-18-20)},
	)
	clicked := false
	g.frame(func(gtx layout.Context) { clicked = foot.Clicked(gtx); draw(gtx) })
	if !clicked {
		t.Error("the footer is not at the bottom of the sidebar")
	}
}
