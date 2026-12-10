// Package animation is what an interface does between two states.
//
//   - Curves (EaseOut, EaseInOut, Overshoot…) and durations close to the
//     phones' own.
//   - Value and Glide move a number, a colour or a point toward a target;
//     Spring does it with physics, keeping a fling's velocity.
//   - Tween is a one-shot transition; Animation adds a delay, repeats
//     (or Forever) and reversing; Keyframes pass through values; Stagger
//     delays the items of a group.
//   - Pressed, Squeeze, Rise, Grow, Slide, Scale, Opacity, Shake and
//     Breathe are the small transforms that make widgets feel like
//     things in the hand.
//   - Layer and Transition animate between screens (push, pop, fade,
//     rise, fall, zoom); Switcher between views in place.
//
// Everything is driven by the frame clock (gtx.Now): a running animation
// asks for the next frame itself, and Reduced turns every animation into
// an instant change (for tests, screenshots and the system's "reduce
// motion" setting).
package animation

import (
	"math"
	"sync/atomic"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
)

// Durations close to the phones' own system animations.
const (
	Quick = 180 * time.Millisecond // switches, segments, small things
	Press = 220 * time.Millisecond // a press easing back
	Fade  = 220 * time.Millisecond // fades, toasts, screens
	Sheet = 350 * time.Millisecond // a sheet rising or falling
	Push  = 360 * time.Millisecond // a screen sliding in or out
)

var reduced atomic.Bool

// SetReduced turns animations off (true) or on. With motion reduced every
// tween is at its target at once and nothing asks for extra frames.
func SetReduced(off bool) { reduced.Store(off) }

// Reduced reports whether animations are off.
func Reduced() bool { return reduced.Load() }

// Curve maps linear progress (0 to 1) to eased progress.
type Curve func(t float32) float32

// Linear is no easing.
func Linear(t float32) float32 { return clamp01(t) }

// EaseOut starts fast and settles gently (cubic): the default.
func EaseOut(t float32) float32 {
	u := 1 - clamp01(t)
	return 1 - u*u*u
}

// EaseOutQuint settles more softly than EaseOut, as iOS moves sheets.
func EaseOutQuint(t float32) float32 {
	u := 1 - clamp01(t)
	return 1 - u*u*u*u*u
}

// EaseInOut accelerates then decelerates (cubic).
func EaseInOut(t float32) float32 {
	t = clamp01(t)
	if t < .5 {
		return 4 * t * t * t
	}
	u := -2*t + 2
	return 1 - u*u*u/2
}

// EaseIn starts slowly (cubic): for things leaving.
func EaseIn(t float32) float32 {
	t = clamp01(t)
	return t * t * t
}

// Overshoot passes the end a little and settles back, as a lightly damped
// spring does (for a timed tween; see Spring for physics).
func Overshoot(t float32) float32 {
	t = clamp01(t)
	if t == 1 {
		return 1
	}
	return float32(1 - math.Exp(-6*float64(t))*math.Cos(9*float64(t)))
}

// Progress is how far (0 to 1, linear) an animation that started at start
// and lasts dur has come at now.
func Progress(start, now time.Time, dur time.Duration) float32 {
	if dur <= 0 || !now.Before(start.Add(dur)) || Reduced() {
		return 1
	}
	if now.Before(start) {
		return 0
	}
	return float32(now.Sub(start)) / float32(dur)
}

// Lerp interpolates from a to b by t.
func Lerp(a, b, t float32) float32 { return a + (b-a)*t }

// Invalidate asks for the next frame.
func Invalidate(gtx layout.Context) { gtx.Execute(op.InvalidateCmd{}) }

func clamp01(v float32) float32 { return max(0, min(1, v)) }
