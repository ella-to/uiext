// Package nav moves between screens and frames them: a navigation Stack
// that pushes and pops screens with the phones' slide (and lets a finger
// swipe a screen back from its edge), top bars (plain, and a large title
// that collapses into a frosted bar as the page scrolls), and the
// adaptive chrome of an app — a tab bar on phones, a rail on small
// tablets, a sidebar on big tablets and desktops — with a Scaffold that
// picks between them by window size.
package nav

import (
	"image"
	"image/color"
	"time"

	"gioui.org/gesture"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"ella.to/uiext/animation"
	"ella.to/uiext/draw"
	"ella.to/uiext/gesturex"
	"ella.to/uiext/i18n"
)

type (
	C = layout.Context
	D = layout.Dimensions
)

// Page is a screen of a Stack.
type Page interface {
	Layout(gtx C) D
}

// PageFunc adapts a function to Page.
type PageFunc func(gtx C) D

// Layout calls f.
func (f PageFunc) Layout(gtx C) D { return f(gtx) }

// Stack is a navigation stack. Push slides a screen in over the current
// one from the trailing edge; Pop slides it back out. With SwipeBack, a
// finger at the leading edge drags the top screen away to go back, as on
// iOS. The zero Stack is empty; set a root with Reset.
type Stack struct {
	// SwipeBack lets a drag from the leading edge pop the top screen.
	SwipeBack bool
	// Edge is how wide the strip at the leading edge that starts a swipe
	// is; zero is 22 dp. EdgeTop and EdgeBottom keep it off bars at the
	// top and bottom of the screen.
	Edge, EdgeTop, EdgeBottom unit.Dp
	// Shadow tints the edge shadow and the dimming of covered screens;
	// zero is black.
	Shadow color.NRGBA

	pages  []Page
	layer  animation.Layer
	under  animation.Layer
	trans  animation.Transition
	swipe  gesturex.Swipe
	popped Page // the page being popped, drawn until its transition ends
	block  int
	now    time.Time
}

// Reset makes p the only page, without animation.
func (s *Stack) Reset(p Page) {
	s.pages = []Page{p}
	s.trans = animation.Transition{}
	s.popped = nil
}

// Push slides p in over the top page.
func (s *Stack) Push(p Page) {
	if len(s.pages) == 0 {
		s.Reset(p)
		return
	}
	s.pages = append(s.pages, p)
	s.start(animation.PushIn, 0)
}

// Pop slides the top page out, back to the one under it. It reports false
// when there is nothing to go back to.
func (s *Stack) Pop() bool { return s.popFrom(0) }

func (s *Stack) popFrom(from float32) bool {
	if len(s.pages) < 2 {
		return false
	}
	s.popped = s.pages[len(s.pages)-1]
	s.pages = s.pages[:len(s.pages)-1]
	s.start(animation.PopOut, from)
	return true
}

// PopToRoot goes back to the first page.
func (s *Stack) PopToRoot() {
	if len(s.pages) < 2 {
		return
	}
	s.popped = s.pages[len(s.pages)-1]
	s.pages = s.pages[:1]
	s.start(animation.PopOut, 0)
}

// Replace swaps the top page for p with a cross-fade.
func (s *Stack) Replace(p Page) {
	if len(s.pages) == 0 {
		s.Reset(p)
		return
	}
	s.pages[len(s.pages)-1] = p
	s.start(animation.CrossFade, 0)
}

func (s *Stack) start(k animation.Kind, from float32) {
	d := animation.Push
	if k == animation.CrossFade {
		d = animation.Fade
	}
	t := animation.Transition{Kind: k, Start: s.now, Duration: time.Duration(float32(d) * (1 - from)), From: from, Shadow: s.Shadow}
	t.Out, t.HasOut = s.layer.Freeze()
	if !t.HasOut {
		t = animation.Transition{}
	}
	s.trans = t
}

// Len is the number of pages.
func (s *Stack) Len() int { return len(s.pages) }

// Top is the page on top; nil when empty.
func (s *Stack) Top() Page {
	if len(s.pages) == 0 {
		return nil
	}
	return s.pages[len(s.pages)-1]
}

// CanPop reports whether there is a page to go back to.
func (s *Stack) CanPop() bool { return len(s.pages) > 1 }

// Animating reports whether a transition or a swipe is under way: the
// screens take no taps meanwhile.
func (s *Stack) Animating(now time.Time) bool { return s.trans.Running(now) || s.swipe.Active() }

// Layout draws the top page with its transition, filling the constraints'
// maximum. Handle Back (gesturex.Back) by calling Pop.
func (s *Stack) Layout(gtx C) D {
	s.now = gtx.Now
	size := gtx.Constraints.Max
	if len(s.pages) == 0 {
		return D{Size: size}
	}
	gtx.Constraints.Min = size
	w := float32(size.X)

	// The swipe back.
	if s.SwipeBack && s.CanPop() {
		s.swipe.Axis = gesture.Horizontal
		s.swipe.FollowText = true
		if s.swipe.Update(gtx, w) {
			s.popFrom(s.swipe.Done)
		}
	}

	top := s.Top()
	animating := s.trans.Running(gtx.Now)
	pg := gtx
	if animating {
		pg = gtx.Disabled()
	}
	in := s.layer.Record(pg, func(gtx C) { top.Layout(gtx) })
	switch {
	case s.swipe.Active() && s.CanPop():
		// The page under follows, live but untouchable.
		under := s.pages[len(s.pages)-2]
		uc := s.under.Record(gtx.Disabled(), func(gtx C) { under.Layout(gtx) })
		s.under.Commit()
		animation.SlideOver(gtx, uc, in, 1-s.swipe.Offset/w, s.Shadow)
	default:
		s.trans.Layout(gtx, in)
	}
	s.layer.Commit()
	if !s.trans.Running(gtx.Now) {
		if s.trans.Kind != animation.None {
			s.trans = animation.Transition{}
			s.layer.Release()
		}
		s.popped = nil
	}
	if animating || s.swipe.Active() {
		gesturex.BlockInput(gtx, &s.block)
	}
	if s.SwipeBack && s.CanPop() && !animating {
		s.edge(gtx)
	}
	return D{Size: size}
}

// edge registers the strip at the leading edge where a swipe starts.
func (s *Stack) edge(gtx C) {
	size := gtx.Constraints.Max
	e := gtx.Dp(s.Edge)
	if e == 0 {
		e = gtx.Dp(22)
	}
	r := image.Rect(0, gtx.Dp(s.EdgeTop), e, size.Y-gtx.Dp(s.EdgeBottom))
	if i18n.IsRTL(gtx) {
		r.Min.X, r.Max.X = size.X-e, size.X
	}
	if r.Empty() {
		return
	}
	defer clip.Rect(r).Push(gtx.Ops).Pop()
	// Taps pass through to the page (a Back button at the edge); only a
	// drag becomes a swipe.
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	s.swipe.Add(gtx.Ops)
}

// Split lays out a list pane and a detail pane side by side with a
// hairline between, for medium and expanded windows; the list takes
// ListShare of the width within [MinList, MaxList].
type Split struct {
	ListShare        float32 // zero is 0.38
	MinList, MaxList unit.Dp // zero: 300 and 420
	Line             color.NRGBA
}

// Layout draws list at the reading start and detail beside it.
func (sp Split) Layout(gtx C, list, detail layout.Widget) D {
	share := sp.ListShare
	if share == 0 {
		share = .38
	}
	lo, hi := sp.MinList, sp.MaxList
	if lo == 0 {
		lo = 300
	}
	if hi == 0 {
		hi = 420
	}
	size := gtx.Constraints.Max
	lw := max(gtx.Dp(lo), min(gtx.Dp(hi), int(float32(size.X)*share)))
	lw = min(lw, size.X)
	lx := 0
	dx := lw
	if i18n.IsRTL(gtx) {
		lx, dx = size.X-lw, 0
	}
	func() {
		defer op.Offset(image.Pt(lx, 0)).Push(gtx.Ops).Pop()
		cg := gtx
		cg.Constraints = layout.Exact(image.Pt(lw, size.Y))
		defer clip.Rect{Max: cg.Constraints.Max}.Push(gtx.Ops).Pop()
		list(cg)
	}()
	func() {
		defer op.Offset(image.Pt(dx, 0)).Push(gtx.Ops).Pop()
		cg := gtx
		cg.Constraints = layout.Exact(image.Pt(size.X-lw, size.Y))
		defer clip.Rect{Max: cg.Constraints.Max}.Push(gtx.Ops).Pop()
		detail(cg)
	}()
	line := lw
	if i18n.IsRTL(gtx) {
		line = size.X - lw
	}
	draw.VLine(gtx, line, .75, sp.Line)
	return D{Size: size}
}
