// Package sheet draws sheets over a screen: a bottom sheet that sizes
// itself to its content and is dragged down to dismiss, or rests at
// detents (peek, half, full) between which it is dragged, an iOS-style
// card that pushes the screen behind it back into a card of its own, a
// full-screen page that rises, and a centred dialog for wide windows.
//
// A Sheet keeps its own state; open it, then lay it out after the screen
// every frame (it draws nothing while closed):
//
// A bottom sheet follows a finger on its top down, one to one; let go
// past a quarter of its height it closes from there, short of it it
// springs back. A tap on the grip (the close button) stays a tap.
//
//	var s sheet.Sheet
//	s.Title = "Add a contact"
//	s.Open(gtx.Now)
//	...
//	screen(gtx)
//	s.Layout(gtx, th, safe, row1, row2, row3)
//
// Rows scroll when they do not fit. A row holding a text field can report
// it with NoteFocus, so the sheet keeps it above the soft keyboard.
//
// Freeze holds a sheet where it is (no drags, nothing the user does closes
// it); Modeless sheets leave the screen around them usable.
//
// A sheet can hold pages: when its rows change to a page opened from the
// one shown (Settings, then one of its screens), Push slides the new page
// in over the old, and Pop slides it away again; set Nested while a page
// has one to go back to, and Back and the close button go back to it.
//
// Closing, a sheet falls away as it last looked: its rows need not be
// laid out any more.
package sheet

import (
	"image"
	"image/color"
	"time"

	"gioui.org/f32"
	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"

	"ella.to/uiext/animation"
	"ella.to/uiext/draw"
	"ella.to/uiext/gesturex"
	"ella.to/uiext/icon"
	"ella.to/uiext/kit"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

type (
	C = layout.Context
	D = layout.Dimensions
)

// Presentation is how a sheet appears.
type Presentation uint8

const (
	// Auto is Bottom in compact windows and Dialog in wider ones.
	Auto Presentation = iota
	// Bottom rises from the bottom edge, as tall as its content (up to
	// most of the screen), with a grab handle; drag it down to dismiss.
	Bottom
	// Card stops a little below the status bar with rounded top corners;
	// draw the screen behind through Behind and it shrinks into a card of
	// its own, as iOS page sheets do. Drag it down to dismiss.
	Card
	// Full covers the whole window, rising from the bottom.
	Full
	// Dialog is a centred panel that grows and fades in over a scrim.
	Dialog
)

// CardStyle is how a Card sheet sits over the screen behind it.
type CardStyle uint8

const (
	// CardShrink shrinks the screen behind into a card of its own, on
	// black, as iOS page sheets do; the sheet's corners are 12 dp.
	CardShrink CardStyle = iota
	// CardDim leaves the screen behind in place and dims it, as Material's
	// bottom sheets do; the sheet's corners are 28 dp.
	CardDim
)

// HeaderStyle is how a sheet's title and close button are arranged.
type HeaderStyle uint8

const (
	// HeaderLeading puts the title at the reading start and the close
	// button at the end (Material, desktops).
	HeaderLeading HeaderStyle = iota
	// HeaderCentered centres the title with a small round close button at
	// the end (iOS).
	HeaderCentered
	// HeaderNone draws no header: the rows bring their own.
	HeaderNone
)

// Sheet is a modal sheet and its state.
type Sheet struct {
	Presentation Presentation
	Header       HeaderStyle
	// Title is shown in the header (translate it yourself).
	Title string
	// Pinned stays between the header and the rows, which scroll under
	// it (tabs, a search field).
	Pinned layout.Widget
	// Persistent sheets ignore the scrim, drags down to dismiss and Back:
	// they close only with Close (a sheet with Detents still moves between
	// them).
	Persistent bool
	// Frozen holds the sheet where it is: no drags, and nothing the user
	// does closes it; its content stays usable (see Freeze).
	Frozen bool
	// Modeless sheets draw no scrim and let the screen around them take
	// taps and scrolls, as a map's sheet does; they ignore taps outside.
	Modeless bool
	// Detents are the heights a Bottom sheet rests at, lowest first (see
	// Detent, PeekHalfFull). The sheet is dragged between them by its top
	// and settles on a spring; pulled well below the lowest it closes,
	// unless Persistent. Empty: the content's height, dragged down to
	// dismiss.
	Detents []Detent
	// InitialDetent is the detent the sheet opens at.
	InitialDetent int
	// NoClose hides the header's close button.
	NoClose bool
	// MaxWidth is a dialog's width (and a bottom sheet's on wide
	// windows); zero is 560.
	MaxWidth unit.Dp
	// Breakpoints decide Auto; zero is layoutx.DefaultBreakpoints.
	Breakpoints layoutx.Breakpoints
	// Keyboard reports that the soft keyboard is up, so a focused row is
	// kept in view (see NoteFocus and layoutx.Keyboard).
	Keyboard bool
	// Inset is around the rows; zero is 20 dp on the sides.
	Inset layoutx.Inset
	// CardStyle is how a Card sits over the screen behind it.
	CardStyle CardStyle
	// Nested is set while the rows are a page opened from another (see
	// Push): Back, the close button and a tap outside go back to it,
	// reported by WentBack, rather than closing the sheet. A drag down
	// still closes it.
	Nested bool
	// Background is the panel's colour; zero is the palette's Surface.
	Background color.NRGBA

	open     bool
	in, out  animation.Tween
	closing  bool
	from     float32 // visibility when closing started
	closed   bool    // closed this frame (Closed reports it once)
	close    widget.Clickable
	scrim    int
	panel    int
	list     layout.List
	swipe    gesturex.Swipe
	curRow   int
	focusRow int
	shownRow int
	visCache float32
	visAt    time.Time
	detent   int
	det      detents
	back     bool // Back on a nested page (WentBack reports it once)

	// The rows are recorded each frame: a page left slides away as it
	// last looked, and so does the sheet as it closes.
	pages   animation.Layer
	pageT   animation.Transition
	snap    op.CallOp // the sheet as it last looked, while it closes
	hasSnap bool
	lastH   int // the panel's height last frame
	turnH   int // the panel's height when the page turned
	pres    Presentation
	block   int
}

// Open shows the sheet, animating it in from now.
func (s *Sheet) Open(now time.Time) {
	if s.open && !s.closing {
		return
	}
	s.open, s.closing, s.closed = true, false, false
	s.swipe.Reset()
	s.swipe.Axis = gesture.Vertical
	// Dragged down past a quarter of its height it closes; short of
	// that it springs back, however fast the finger moved.
	s.swipe.Threshold = 0.25
	s.swipe.Fling = -1
	s.list.Position = layout.Position{}
	s.focusRow, s.shownRow = -1, -1
	s.detent = max(0, min(s.InitialDetent, len(s.Detents)-1))
	s.det = detents{}
	s.back, s.pageT, s.hasSnap, s.lastH = false, animation.Transition{}, false, 0
	s.pages.Release()
	s.in.Start(now, animation.Sheet)
	s.in.Curve = animation.EaseOutQuint
}

// Close hides the sheet, animating it out from now (from where it is, if
// it is still coming in).
func (s *Sheet) Close(now time.Time) { s.closeFrom(now, s.visCache) }

func (s *Sheet) closeFrom(now time.Time, from float32) {
	if !s.open || s.closing {
		return
	}
	s.closing, s.from = true, max(from, 0.02)
	// It falls away as it last looked.
	s.snap, s.hasSnap = s.pages.Freeze()
	s.pageT = animation.Transition{}
	d := time.Duration(float32(animation.Sheet)*s.from) + time.Millisecond
	s.out.Start(now, d)
	s.out.Curve = animation.EaseOut
	// This frame already worked out how far up the sheet is (before a
	// drag let go, say): it is now where the close starts, or the frame
	// would draw it back at the top for a moment, a flash before it falls.
	s.visCache = s.from
}

// Push slides new rows in over the sheet's current ones, from the
// trailing edge: call it as the rows change to a page opened from the one
// shown. On a dialog the pages cross-fade.
func (s *Sheet) Push(now time.Time) { s.turn(now, animation.PushIn) }

// Pop slides the current rows away to the trailing edge, uncovering the
// page they were opened from: call it as the rows go back to it.
func (s *Sheet) Pop(now time.Time) { s.turn(now, animation.PopOut) }

func (s *Sheet) turn(now time.Time, k animation.Kind) {
	if !s.open || s.closing {
		return
	}
	t := animation.Transition{Kind: k, Start: now, Duration: animation.Push, Curve: animation.EaseOutQuint}
	if s.pres == Dialog {
		t.Kind, t.Duration = animation.CrossFade, animation.Fade
	}
	if t.Out, t.HasOut = s.pages.Freeze(); t.HasOut {
		s.pageT, s.turnH = t, s.lastH
	}
	s.list.Position = layout.Position{} // a page opens at its top
	s.focusRow, s.shownRow = -1, -1
}

// WentBack reports, once, that the user went back from a Nested page
// (Back, the close button, a tap outside): show the page it came from,
// and Pop.
func (s *Sheet) WentBack() bool {
	b := s.back
	s.back = false
	return b
}

// List is the list the rows scroll in: to scroll them yourself, or to
// see how far they are scrolled.
func (s *Sheet) List() *layout.List { return &s.list }

// Animating reports whether the sheet is rising, falling or turning a
// page at now: a time to keep taps from the screen. Following a finger,
// and settling back after it, is not: a finger may catch the sheet again.
func (s *Sheet) Animating(now time.Time) bool {
	if !s.open {
		return false
	}
	return s.in.RunningAt(now) || (s.closing && s.out.RunningAt(now)) || s.pageT.Running(now)
}

// Visible reports whether the sheet is open or still animating out.
func (s *Sheet) Visible() bool { return s.open }

// IsOpen reports whether the sheet is open and not closing.
func (s *Sheet) IsOpen() bool { return s.open && !s.closing }

// Closed reports, once, that the user closed the sheet (scrim, close
// button, drag, Back): do what closing it means (forget a draft).
func (s *Sheet) Closed() bool {
	c := s.closed
	s.closed = false
	return c
}

// progress advances the sheet's animations for this frame and returns its
// visibility; it finishes a close.
func (s *Sheet) progress(gtx C) float32 {
	if s.visAt == gtx.Now && !gtx.Now.IsZero() {
		return s.visCache
	}
	v := float32(0)
	switch {
	case !s.open:
	case s.closing:
		p := s.out.Progress(gtx)
		v = s.from * (1 - p)
		if !s.out.Running() {
			s.open, s.closing = false, false
			v = 0
			s.hasSnap = false
			s.pages.Release()
		}
	default:
		v = s.in.Progress(gtx)
	}
	s.visCache, s.visAt = v, gtx.Now
	return v
}

func (s *Sheet) presentation(gtx C) Presentation {
	if s.Presentation != Auto {
		return s.Presentation
	}
	b := s.Breakpoints
	if b == (layoutx.Breakpoints{}) {
		b = layoutx.DefaultBreakpoints
	}
	if b.ClassOf(gtx) == layoutx.Compact {
		return Bottom
	}
	return Dialog
}

// Behind draws the screen under a Card sheet (w), shrunk, rounded and
// dimmed as much as the sheet is up, on black. For other presentations it
// just draws w. Call it in place of drawing the screen while the sheet is
// visible.
func (s *Sheet) Behind(gtx C, safe layoutx.SafeArea, w layout.Widget) D {
	v := s.progress(gtx)
	if d := s.swipe.Fraction(float32(gtx.Constraints.Max.Y)); d > 0 {
		v = min(v, 1-d)
	}
	size := gtx.Constraints.Max
	if v <= 0 || s.presentation(gtx) != Card {
		return w(gtx)
	}
	if s.CardStyle == CardDim {
		d := w(gtx.Disabled())
		draw.Scrim(gtx, size, color.NRGBA{}, 0.32*v)
		return d
	}
	paint.FillShape(gtx.Ops, color.NRGBA{A: 255}, clip.Rect{Max: size}.Op())
	sc := 1 - 0.07*v
	origin := f32.Pt(float32(size.X)/2, float32(gtx.Dp(safe.Top)))
	defer op.Affine(f32.Affine2D{}.Scale(origin, f32.Pt(sc, sc)).Offset(f32.Pt(0, float32(gtx.Dp(6))*v))).Push(gtx.Ops).Pop()
	r := int(float32(gtx.Dp(12)) * v * 1.4)
	defer draw.PushRRect(gtx, image.Rectangle{Max: size}, draw.Uniform(r)).Pop()
	d := w(gtx.Disabled())
	draw.Scrim(gtx, size, color.NRGBA{}, 0.18*v)
	return d
}

// NoteFocus tells the sheet that the row being laid out holds ed; when ed
// has the focus and the keyboard is up, the sheet keeps that row in view.
func (s *Sheet) NoteFocus(gtx C, ed *widget.Editor) {
	if gtx.Focused(ed) {
		s.focusRow = s.curRow
	}
}

// Layout draws the sheet over the constraints' maximum (the window):
// scrim, panel, header, pinned area and rows. safe is the window's safe
// area. It draws nothing when the sheet is closed.
func (s *Sheet) Layout(gtx C, th *theme.Theme, safe layoutx.SafeArea, rows ...layout.Widget) D {
	full := gtx.Constraints.Max
	if !s.open {
		return D{Size: full}
	}
	live := !s.closing
	pres := s.presentation(gtx)
	dismissable := !s.Persistent && !s.Frozen
	s.pres = pres
	dismiss := func() {
		if s.Nested {
			s.back = true
			return
		}
		s.closed = true
		s.Close(gtx.Now)
	}
	// While pages slide, the sheet takes no taps, nor Back.
	steady := !s.pageT.Running(gtx.Now)
	if live && dismissable {
		if (s.close.Clicked(gtx) || gesturex.Back(gtx)) && steady {
			dismiss()
		}
		for !s.Modeless {
			ev, ok := gtx.Event(pointer.Filter{Target: &s.scrim, Kinds: pointer.Press})
			if !ok {
				break
			}
			if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Press && steady {
				dismiss()
			}
		}
	}
	vis := s.progress(gtx)
	if !s.open {
		return D{Size: full}
	}
	if s.closing {
		gtx = gtx.Disabled()
	}

	// The scrim: dims the screen (not behind a card, which dims itself)
	// and takes taps outside the panel.
	scrimA := vis
	if d := s.swipe.Offset; d > 0 {
		scrimA = vis * (1 - s.swipe.Fraction(float32(full.Y)))
	}
	if !s.Modeless {
		if pres != Card {
			draw.Scrim(gtx, full, th.Palette.Scrim, scrimA)
		}
		area := clip.Rect{Max: full}.Push(gtx.Ops)
		event.Op(gtx.Ops, &s.scrim)
		area.Pop()
	}

	// The panel's size and place.
	width := full.X
	maxW := gtx.Dp(s.MaxWidth)
	if maxW == 0 {
		maxW = gtx.Dp(560)
	}
	maxH := full.Y * 92 / 100
	top := 0
	switch pres {
	case Dialog:
		width = min(maxW, full.X-gtx.Dp(32))
		maxH = full.Y * 86 / 100
	case Bottom:
		width = min(width, maxW) // a readable width on wide windows
	case Card:
		top = gtx.Dp(safe.Top + 10)
		maxH = full.Y - top
	case Full:
		maxH = full.Y
	}
	inset := s.Inset
	if inset == (layoutx.Inset{}) {
		inset = layoutx.Inset{Start: 20, End: 20, Bottom: 20}
	}
	if pres != Dialog {
		inset.Bottom += safe.Bottom
	}
	header := s.header(th, pres, safe)
	height := maxH
	withDetents := pres == Bottom && len(s.Detents) > 0
	switch {
	case withDetents:
		hs := s.heights(maxH, func() int { return s.natural(gtx, width, header, inset, rows) })
		height = int(s.updateDetents(gtx, hs, maxH, live))
	case (pres == Bottom || pres == Dialog) && s.closing && s.lastH > 0:
		height = s.lastH // the rows are not laid out while it falls away
	case pres == Bottom || pres == Dialog:
		height = min(maxH, s.natural(gtx, width, header, inset, rows))
		if s.pageT.Running(gtx.Now) && s.turnH > 0 {
			// The panel grows or shrinks to the new page as it slides in.
			height = int(animation.Lerp(float32(s.turnH), float32(height), s.pageT.P(gtx.Now)) + .5)
		}
	}
	if live {
		s.lastH = height
	}
	size := image.Pt(width, max(height, 1))
	x := (full.X - width) / 2
	y := full.Y - height

	if !withDetents && live && (pres == Bottom || pres == Card) && dismissable {
		if s.swipe.Update(gtx, float32(height)) {
			s.closed = true
			s.closeFrom(gtx.Now, max(0.02, 1-s.swipe.Done))
		}
	}
	switch pres {
	case Bottom, Card, Full:
		y += int((1-vis)*float32(height) + s.swipe.Offset)
	case Dialog:
		y = (full.Y - height) / 2
		sc := 0.94 + 0.06*vis
		c := f32.Pt(float32(x)+float32(width)/2, float32(y)+float32(height)/2)
		defer op.Affine(f32.Affine2D{}.Scale(c, f32.Pt(sc, sc))).Push(gtx.Ops).Pop()
		defer draw.Opacity(gtx, vis).Pop()
	}
	defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()

	// The panel.
	r := gtx.Dp(th.Shape.XLarge)
	cs := draw.Uniform(r)
	switch pres {
	case Bottom, Card:
		cs = draw.Top(r)
		if pres == Card && s.CardStyle == CardDim {
			cs = draw.Top(gtx.Dp(28))
		} else if pres == Card {
			cs = draw.Top(gtx.Dp(12))
		}
		draw.EdgeShadow(gtx, image.Rect(0, -gtx.Dp(16), width, 0), false, color.NRGBA{A: 60}, vis)
	case Full:
		cs = draw.Corners{}
	case Dialog:
		draw.DeepShadow(th.Palette.Shadow).Layout(gtx, size, r)
	}
	bg := s.Background
	if bg == (color.NRGBA{}) {
		bg = th.Palette.Surface
	}
	panel := clip.Rect{Max: size}.Push(gtx.Ops)
	event.Op(gtx.Ops, &s.panel) // taps on the panel do not reach the scrim
	for {
		if _, ok := gtx.Event(pointer.Filter{Target: &s.panel, Kinds: pointer.Press | pointer.Release}); !ok {
			break
		}
	}
	cg := gtx
	cg.Constraints = layout.Exact(size)
	clipPanel := draw.PushRRect(gtx, draw.Rect(size), cs)
	turning := s.pageT.Running(gtx.Now)
	switch {
	case s.closing && s.hasSnap:
		// Falling away as it last looked; it takes no taps.
		s.snap.Add(gtx.Ops)
		gesturex.BlockInput(cg, &s.block)
	default:
		if turning {
			cg = cg.Disabled()
			// The pages may be shorter than the panel as it grows.
			paint.FillShape(gtx.Ops, bg, clip.Rect{Max: size}.Op())
		}
		page := s.pages.Record(cg, func(gtx C) {
			paint.FillShape(gtx.Ops, bg, clip.Rect{Max: size}.Op())
			s.content(gtx, header, inset, rows)
		})
		s.pageT.Layout(cg, page)
		s.pages.Commit()
		if turning {
			// The pages take no taps while they slide.
			gesturex.BlockInput(cg, &s.block)
			animation.Invalidate(gtx)
		} else if s.pageT.Kind != animation.None {
			s.pageT = animation.Transition{}
			s.pages.Release()
		}
	}
	clipPanel.Pop()
	if pres == Dialog && th.Feel.CardBorder {
		draw.StrokeCorners(gtx, draw.Rect(size), cs, 1, th.Palette.Border)
	}
	if withDetents && live && !s.Frozen {
		s.det.top = float32(y)
		s.detentGrip(gtx, image.Rect(0, 0, width, gtx.Dp(72)))
	}
	if !withDetents && live && (pres == Bottom || pres == Card) && dismissable {
		// The grip: the top of the panel drags it; taps pass through to
		// the header's buttons. The panel moves with the drag, so the
		// swipe is told where it is to follow the finger on the screen.
		grip := clip.Rect{Max: image.Pt(width, gtx.Dp(72))}.Push(gtx.Ops)
		s.swipe.Origin = float32(y)
		s.swipe.Add(gtx.Ops)
		grip.Pop()
	}
	panel.Pop()
	return D{Size: full}
}

func (s *Sheet) content(gtx C, header layout.Widget, inset layoutx.Inset, rows []layout.Widget) D {
	s.list.Axis = layout.Vertical
	scroll := func(gtx C) D {
		s.focusRow = -1
		d := s.list.Layout(gtx, len(rows), func(gtx C, i int) D {
			s.curRow = i
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			in := inset
			in.Top, in.Bottom = 0, 0
			if i == len(rows)-1 {
				in.Bottom = inset.Bottom
			}
			return in.Layout(gtx, rows[i])
		})
		if gesturex.KeepVisible(&s.list, s.focusRow, s.Keyboard, &s.shownRow) {
			animation.Invalidate(gtx)
		}
		return d
	}
	kids := []layout.FlexChild{layout.Rigid(header)}
	if s.Pinned != nil {
		kids = append(kids, layout.Rigid(func(gtx C) D {
			in := inset
			in.Top, in.Bottom = 4, 10
			return in.Layout(gtx, s.Pinned)
		}))
	}
	kids = append(kids, layout.Flexed(1, scroll))
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
}

// natural measures the panel's height for its content at width.
func (s *Sheet) natural(gtx C, width int, header layout.Widget, inset layoutx.Inset, rows []layout.Widget) int {
	m := op.Record(gtx.Ops)
	defer m.Stop()
	mg := gtx
	mg.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, 1<<24)}
	h := header(mg).Size.Y
	if s.Pinned != nil {
		pi := inset
		pi.Top, pi.Bottom = 4, 10
		h += pi.Layout(mg, s.Pinned).Size.Y
	}
	ri := inset
	ri.Top = 0
	h += ri.Layout(mg, func(gtx C) D {
		y := 0
		for _, r := range rows {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			y += r(gtx).Size.Y
		}
		return D{Size: image.Pt(gtx.Constraints.Max.X, y)}
	}).Size.Y
	return h
}

// header is the sheet's grab handle, title and close button.
func (s *Sheet) header(th *theme.Theme, pres Presentation, safe layoutx.SafeArea) layout.Widget {
	return func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		var kids []layout.Widget
		if pres == Full {
			kids = append(kids, layoutx.VGap(safe.Top))
		}
		if (pres == Bottom || pres == Card) && !s.Frozen && (!s.Persistent || len(s.Detents) > 0) {
			kids = append(kids, func(gtx C) D { return Grabber(gtx, th) })
		} else {
			kids = append(kids, layoutx.VGap(10))
		}
		switch s.Header {
		case HeaderNone:
		case HeaderCentered:
			kids = append(kids, func(gtx C) D { return s.centeredHeader(gtx, th) })
		default:
			kids = append(kids, func(gtx C) D { return s.leadingHeader(gtx, th) })
		}
		return layoutx.Stretch(gtx, kids...)
	}
}

func (s *Sheet) leadingHeader(gtx C, th *theme.Theme) D {
	return layoutx.Inset{Top: 4, Bottom: 10, Start: 20, End: 12}.Layout(gtx, func(gtx C) D {
		return layoutx.Row{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, th.Text(th.Type.Title, s.Title).One().Layout),
			layout.Rigid(layoutx.If(!s.NoClose && !s.Persistent && !s.Frozen, func(gtx C) D {
				b := kit.KindIconButton(th, &s.close, kit.Secondary, icon.Close)
				b.Size, b.Round, b.IconSize = th.Feel.SmallControl, true, th.Feel.SmallControl/2
				b.Foreground = th.Palette.Muted
				return b.Layout(gtx)
			})),
		)
	})
}

func (s *Sheet) centeredHeader(gtx C, th *theme.Theme) D {
	d := unit.Dp(30)
	return layoutx.Inset{Top: 2, Bottom: 8, Start: 12, End: 12}.Layout(gtx, func(gtx C) D {
		return layoutx.Row{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(layout.Spacer{Width: d, Height: d}.Layout), // balances the button
			layout.Flexed(1, func(gtx C) D {
				return layout.Center.Layout(gtx, th.Text(th.Type.Headline, s.Title).One().Layout)
			}),
			layout.Rigid(func(gtx C) D {
				if s.NoClose || s.Persistent || s.Frozen {
					return layout.Spacer{Width: d, Height: d}.Layout(gtx)
				}
				b := kit.KindIconButton(th, &s.close, kit.Secondary, icon.Close)
				b.Size, b.Round, b.IconSize = d, true, 14
				b.Foreground = th.Palette.Muted
				return b.Layout(gtx)
			}),
		)
	})
}

// Grabber is a sheet's grab handle: a short pill centred above the
// header, as on both phones' sheets.
func Grabber(gtx C, th *theme.Theme) D {
	w, h := gtx.Dp(36), gtx.Dp(5)
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(18))
	x := (size.X - w) / 2
	r := image.Rect(x, gtx.Dp(7), x+w, gtx.Dp(7)+h)
	draw.Fill(gtx, r, h/2, draw.Fade(th.Palette.Muted, .45))
	return D{Size: size}
}
