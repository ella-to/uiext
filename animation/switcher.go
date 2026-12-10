package animation

import (
	"image"
	"math"
	"time"

	"gioui.org/f32"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

// Switcher animates between views in place: when the key it is given
// changes (a step of a form, a tab's content, a loaded state replacing a
// spinner), the old view leaves as a snapshot while the new one comes in
// live. The zero Switcher cross-fades.
//
//	var steps animation.Switcher
//	steps.Kind = animation.SlideForward // or SlideBack when going back
//	steps.Layout(gtx, step, func(gtx C) D { return stepView(gtx, step) })
type Switcher struct {
	Kind     SwitchKind
	Duration time.Duration // zero is Push for slides, Fade otherwise
	Curve    Curve

	key     any
	keyed   bool
	layer   Layer
	out     op.CallOp
	hasOut  bool
	kind    SwitchKind
	start   time.Time
	outSize image.Point
}

// SwitchKind is how a Switcher moves from one view to the next.
type SwitchKind uint8

const (
	FadeThrough  SwitchKind = iota // the old view fades out over the new
	SlideForward                   // the new view comes from the trailing edge, the old leaves to the leading edge
	SlideBack                      // the reverse: going back a step
	RiseThrough                    // the new view rises and fades in as the old fades
	ScaleThrough                   // the new view grows in as the old fades
)

// Layout lays out w for key, animating from the previous key's view when
// the key changes. The switch's size is the new view's.
func (s *Switcher) Layout(gtx layout.Context, key any, w layout.Widget) layout.Dimensions {
	if !s.keyed {
		s.key, s.keyed = key, true
	} else if key != s.key {
		s.key = key
		s.out, s.hasOut = s.layer.Freeze()
		s.kind, s.start = s.Kind, gtx.Now
	}
	var d layout.Dimensions
	in := s.layer.Record(gtx, func(gtx layout.Context) { d = w(gtx) })
	s.layer.Commit()
	dur := s.Duration
	if dur == 0 {
		dur = Fade
		if s.kind == SlideForward || s.kind == SlideBack {
			dur = Push
		}
	}
	if !s.hasOut || Reduced() || !gtx.Now.Before(s.start.Add(dur)) {
		if s.hasOut {
			s.hasOut = false
			s.layer.Release()
		}
		in.Add(gtx.Ops)
		return d
	}
	c := s.Curve
	if c == nil {
		c = EaseOut
	}
	p := c(Progress(s.start, gtx.Now, dur))
	Invalidate(gtx)
	width := float32(max(d.Size.X, gtx.Constraints.Max.X))
	drawAt := func(call op.CallOp, dx float32, opacity float32, scale float32, dy float32) {
		defer op.Offset(image.Pt(int(dx), int(dy))).Push(gtx.Ops).Pop()
		if scale != 1 {
			ctr := f32.Pt(float32(d.Size.X)/2, float32(d.Size.Y)/2)
			defer op.Affine(f32.Affine2D{}.Scale(ctr, f32.Pt(scale, scale))).Push(gtx.Ops).Pop()
		}
		defer paint.PushOpacity(gtx.Ops, max(0, min(1, opacity))).Pop()
		call.Add(gtx.Ops)
	}
	switch s.kind {
	case SlideForward, SlideBack:
		dir := float32(1)
		if s.kind == SlideBack {
			dir = -1
		}
		if gtx.Locale.Direction.Progression() == system.TowardOrigin { // right to left
			dir = -dir
		}
		shift := width * 0.3
		drawAt(s.out, -dir*shift*p, 1-p, 1, 0)
		drawAt(in, dir*shift*(1-p), p, 1, 0)
	case RiseThrough:
		drawAt(s.out, 0, 1-p*1.4, 1, 0)
		drawAt(in, 0, p, 1, float32(gtx.Dp(unit.Dp(12)))*(1-p))
	case ScaleThrough:
		drawAt(s.out, 0, 1-p*1.4, 1+.03*p, 0)
		drawAt(in, 0, p, .94+.06*p, 0)
	default:
		in.Add(gtx.Ops)
		drawAt(s.out, 0, 1-p, 1, 0)
	}
	return d
}

// Shake lays w out shaking sideways as t goes from 0 to 1, fading out: a
// field refusing a wrong password. Start an Animation of about 450 ms on
// the error and pass its linear progress.
func Shake(gtx layout.Context, t float32, amplitude unit.Dp, w layout.Widget) layout.Dimensions {
	if t <= 0 || t >= 1 {
		return w(gtx)
	}
	a := float32(gtx.Dp(amplitude)) * (1 - t)
	dx := a * float32(math.Sin(float64(t)*math.Pi*8))
	defer op.Offset(image.Pt(int(dx), 0)).Push(gtx.Ops).Pop()
	return w(gtx)
}
