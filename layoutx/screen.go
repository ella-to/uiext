package layoutx

import (
	"image"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// SizeClass sorts windows by width, so a layout can put more panes side
// by side when there is room: a phone, a small tablet (or a phone on its
// side), a big tablet or a desktop.
type SizeClass uint8

const (
	Compact  SizeClass = iota // phones: one pane, tab bar at the bottom
	Medium                    // small tablets: a rail and two panes
	Expanded                  // big tablets, desktops: a sidebar and two or three panes
)

// String names the class: "compact", "medium" or "expanded".
func (s SizeClass) String() string {
	switch s {
	case Medium:
		return "medium"
	case Expanded:
		return "expanded"
	}
	return "compact"
}

// Breakpoints are the widths (dp) where the size classes start.
type Breakpoints struct {
	Medium, Expanded unit.Dp
}

// DefaultBreakpoints: below 600 dp is compact, from 840 dp expanded
// (Material's window size classes).
var DefaultBreakpoints = Breakpoints{Medium: 600, Expanded: 840}

// Class is the size class of a width in dp.
func (b Breakpoints) Class(width unit.Dp) SizeClass {
	switch {
	case width >= b.Expanded:
		return Expanded
	case width >= b.Medium:
		return Medium
	}
	return Compact
}

// ClassOf is the size class of gtx's maximum width.
func (b Breakpoints) ClassOf(gtx layout.Context) SizeClass {
	return b.Class(unit.Dp(float32(gtx.Constraints.Max.X) / gtx.Metric.PxPerDp))
}

// Adaptive picks the widget for gtx's size class: the largest one given
// that fits (nil entries fall back to the smaller class).
type Adaptive struct {
	Breakpoints               Breakpoints // zero: DefaultBreakpoints
	Compact, Medium, Expanded layout.Widget
}

// Layout lays out the widget for the window's size class.
func (a Adaptive) Layout(gtx layout.Context) layout.Dimensions {
	b := a.Breakpoints
	if b == (Breakpoints{}) {
		b = DefaultBreakpoints
	}
	w := a.Compact
	switch b.ClassOf(gtx) {
	case Expanded:
		w = firstNonNil(a.Expanded, a.Medium, a.Compact)
	case Medium:
		w = firstNonNil(a.Medium, a.Compact)
	}
	if w == nil {
		return layout.Dimensions{}
	}
	return w(gtx)
}

func firstNonNil(ws ...layout.Widget) layout.Widget {
	for _, w := range ws {
		if w != nil {
			return w
		}
	}
	return nil
}

// SafeArea is the part of the window the system draws over: the status
// bar, the home indicator, a notch, the soft keyboard. Gio reports it in
// app.FrameEvent.Insets.
type SafeArea struct {
	Top, Bottom, Left, Right unit.Dp
}

// Layout lays w out inside the safe area.
func (s SafeArea) Layout(gtx layout.Context, w layout.Widget) layout.Dimensions {
	return layout.Inset{Top: s.Top, Bottom: s.Bottom, Left: s.Left, Right: s.Right}.Layout(gtx, w)
}

// Keyboard tells whether the soft keyboard is up. Android reports the
// keyboard as the bottom inset; iOS shrinks the window instead. Update it
// with every frame's insets.
type Keyboard struct {
	// Threshold is how tall the bottom inset, or how much shorter the
	// window, must be to be the keyboard rather than the system's bars;
	// zero is 120 dp.
	Threshold unit.Dp
	// Up reports whether the keyboard is up (after Update).
	Up bool

	fullW, fullH int
}

// Update looks at this frame's window (gtx's maximum) and safe area and
// returns the safe area to lay out with: when the window itself has
// shrunk for the keyboard, the bottom inset under it is dropped.
func (k *Keyboard) Update(gtx layout.Context, safe SafeArea) SafeArea {
	min := k.Threshold
	if min == 0 {
		min = 120
	}
	w, h := gtx.Constraints.Max.X, gtx.Constraints.Max.Y
	if w != k.fullW || h > k.fullH {
		k.fullW, k.fullH = w, h
	}
	switch {
	case safe.Bottom > min: // Android: the keyboard is the bottom inset
		k.Up = true
	case k.fullH-h > gtx.Dp(min): // iOS: the window shrank
		k.Up = true
		safe.Bottom = 0
	default:
		k.Up = false
	}
	return safe
}

// CenteredScroll lays a column out in the middle of the screen (a login
// form, an empty state) and scrolls it when it is taller than the screen,
// as it becomes when the keyboard is up or the text is large.
type CenteredScroll struct {
	List layout.List
	// MaxWidth caps the column's width; zero is no cap.
	MaxWidth unit.Dp
	// Inset is the space around the column.
	Inset Inset

	lifted bool
}

// Layout lays w out. When lift is true (the keyboard came up while a field
// in w has the focus) and w does not fit, it scrolls to the end once, so
// that the form's fields and button are above the keyboard.
func (c *CenteredScroll) Layout(gtx layout.Context, lift bool, w layout.Widget) layout.Dimensions {
	inner := func(gtx layout.Context) layout.Dimensions {
		return c.Inset.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			if c.MaxWidth > 0 {
				gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(c.MaxWidth))
			}
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return w(gtx)
		})
	}
	m := op.Record(gtx.Ops)
	cg := gtx
	cg.Constraints.Min = image.Point{}
	cg.Constraints.Max.Y = 1 << 24
	d := inner(cg)
	call := m.Stop()
	switch {
	case !lift:
		c.lifted = false
	case !c.lifted && d.Size.Y > gtx.Constraints.Max.Y:
		c.lifted = true
		c.List.Position = layout.Position{Offset: d.Size.Y}
	}
	if d.Size.Y <= gtx.Constraints.Max.Y {
		off := image.Pt((gtx.Constraints.Max.X-d.Size.X)/2, (gtx.Constraints.Max.Y-d.Size.Y)/2)
		t := op.Offset(off).Push(gtx.Ops)
		call.Add(gtx.Ops)
		t.Pop()
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}
	c.List.Axis = layout.Vertical
	return c.List.Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
		return layout.Center.Layout(gtx, inner)
	})
}

// InsetsWait holds back drawing for a moment on phones whose first frames
// come before the system bars' sizes are known (Android reports them after
// the first layout: drawing before puts the screen under the status bar,
// and it jumps a moment later). Ready reports whether to draw; until then
// draw just the background.
type InsetsWait struct {
	// Wait is how long to wait at most; zero is 400 ms.
	Wait time.Duration

	first time.Time
	done  bool
}

// Ready reports whether the insets are known (top is non-zero) or the wait
// is over. phone reports whether the platform has system bars at all.
func (w *InsetsWait) Ready(gtx layout.Context, phone bool, top unit.Dp) bool {
	if w.done || !phone || top > 0 {
		w.done = true
		return true
	}
	d := w.Wait
	if d == 0 {
		d = 400 * time.Millisecond
	}
	if w.first.IsZero() {
		w.first = gtx.Now
	}
	if gtx.Now.Sub(w.first) >= d {
		w.done = true
		return true
	}
	gtx.Execute(op.InvalidateCmd{At: w.first.Add(d)})
	return false
}
