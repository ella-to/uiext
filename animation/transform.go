package animation

import (
	"image"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Pressable is a widget state that records its presses: *widget.Clickable,
// *widget.Bool.
type Pressable interface {
	Pressed() bool
	History() []widget.Press
}

// Pressed is how pressed c looks, 0 to 1: 1 while a finger or button is
// down on it, easing back to 0 over Press after it lifts. A tap shorter
// than a frame still flashes. It needs no state beyond the widget's own.
func Pressed(gtx layout.Context, c Pressable) float32 {
	if c.Pressed() {
		return 1
	}
	if Reduced() {
		return 0
	}
	h := c.History()
	if len(h) == 0 {
		return 0
	}
	end := h[len(h)-1].End
	if end.IsZero() {
		return 0
	}
	t := gtx.Now.Sub(end)
	if t < 0 || t >= Press {
		return 0
	}
	Invalidate(gtx)
	return 1 - EaseOut(float32(t)/float32(Press))
}

// Press depths for Squeeze: buttons give more than whole rows do.
const (
	DepthButton = 0.035
	DepthIcon   = 0.05
	DepthRow    = 0.015
)

// Squeeze lays w out a little smaller about its centre while pressed:
// amount 0 to 1, scaled down by depth at a full press (a few percent).
func Squeeze(gtx layout.Context, amount, depth float32, w layout.Widget) layout.Dimensions {
	if amount <= 0 || depth <= 0 {
		return w(gtx)
	}
	return Scale(gtx, 1-depth*amount, w)
}

// Scale lays w out scaled by s about its centre.
func Scale(gtx layout.Context, s float32, w layout.Widget) layout.Dimensions {
	if s == 1 {
		return w(gtx)
	}
	m := op.Record(gtx.Ops)
	d := w(gtx)
	call := m.Stop()
	c := f32.Pt(float32(d.Size.X)/2, float32(d.Size.Y)/2)
	defer op.Affine(f32.Affine2D{}.Scale(c, f32.Pt(s, s))).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	return d
}

// Opacity lays w out at opacity o (0 to 1).
func Opacity(gtx layout.Context, o float32, w layout.Widget) layout.Dimensions {
	if o >= 1 {
		return w(gtx)
	}
	defer paint.PushOpacity(gtx.Ops, max(0, o)).Pop()
	return w(gtx)
}

// Rise lays w out fading in and rising into place by distance as t goes
// from 0 to 1 (a new screen, a toast, a message arriving).
func Rise(gtx layout.Context, t float32, distance unit.Dp, w layout.Widget) layout.Dimensions {
	if t >= 1 {
		return w(gtx)
	}
	defer op.Offset(image.Pt(0, int((1-t)*float32(gtx.Dp(distance))))).Push(gtx.Ops).Pop()
	defer paint.PushOpacity(gtx.Ops, max(0, t)).Pop()
	return w(gtx)
}

// Grow lays w out fading in and growing from scale from to 1 as t goes
// from 0 to 1 (a dialog appearing).
func Grow(gtx layout.Context, t, from float32, w layout.Widget) layout.Dimensions {
	if t >= 1 {
		return w(gtx)
	}
	defer paint.PushOpacity(gtx.Ops, max(0, t)).Pop()
	return Scale(gtx, Lerp(from, 1, t), w)
}

// Slide lays w out moved by a fraction of its own size: dx, dy from -1 to
// 1 (0 is in place).
func Slide(gtx layout.Context, dx, dy float32, w layout.Widget) layout.Dimensions {
	if dx == 0 && dy == 0 {
		return w(gtx)
	}
	m := op.Record(gtx.Ops)
	d := w(gtx)
	call := m.Stop()
	off := image.Pt(int(dx*float32(d.Size.X)), int(dy*float32(d.Size.Y)))
	defer op.Offset(off).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	return d
}

// Breathe is a slow pulse between lo and hi over period, for a recording
// dot or a waiting indicator. It asks for the next frame.
func Breathe(gtx layout.Context, period int64, lo, hi float32) float32 {
	if Reduced() || period <= 0 {
		return hi
	}
	ph := float32(gtx.Now.UnixMilli()%period) / float32(period)
	tri := 2*ph - 1
	if tri < 0 {
		tri = -tri
	}
	Invalidate(gtx)
	return lo + (hi-lo)*tri
}
