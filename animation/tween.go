package animation

import (
	"time"

	"gioui.org/layout"
)

// Value glides toward a target instead of jumping: a switch's knob, a
// segmented control's highlight, a badge's width. The zero Value starts at
// the first target it is given, without animating.
//
//	var knob animation.Value
//	x := knob.Animate(gtx, target, animation.Quick) // each frame
type Value struct {
	from, to float32
	start    time.Time
	dur      time.Duration
	set      bool
	// Curve eases the motion; nil is EaseOut.
	Curve Curve
}

// Animate returns the value at the frame's time, moving toward target over
// dur whenever target changes. While it moves it asks for the next frame.
func (v *Value) Animate(gtx layout.Context, target float32, dur time.Duration) float32 {
	now := gtx.Now
	if !v.set {
		v.from, v.to, v.set = target, target, true
	}
	if target != v.to {
		v.from, v.to, v.start, v.dur = v.At(now), target, now, dur
	}
	x := v.At(now)
	if v.Running(now) {
		Invalidate(gtx)
	}
	return x
}

// Set jumps to x with no animation.
func (v *Value) Set(x float32) { v.from, v.to, v.set, v.dur = x, x, true, 0 }

// Target is where the value is heading.
func (v *Value) Target() float32 { return v.to }

// At is the value at now, without asking for frames.
func (v *Value) At(now time.Time) float32 {
	c := v.Curve
	if c == nil {
		c = EaseOut
	}
	return Lerp(v.from, v.to, c(Progress(v.start, now, v.dur)))
}

// Running reports whether the value is still moving at now.
func (v *Value) Running(now time.Time) bool {
	return v.dur > 0 && !Reduced() && now.Before(v.start.Add(v.dur))
}

// Tween is a one-shot transition: started at a moment, it runs from 0 to
// 1 over its duration. Use it for things that happen once (a screen
// fading in, a toast rising) rather than follow a target.
type Tween struct {
	at  time.Time
	dur time.Duration
	// Curve eases the progress; nil is EaseOut.
	Curve Curve
}

// Start (re)starts the tween at now, to last d.
func (t *Tween) Start(now time.Time, d time.Duration) { t.at, t.dur = now, d }

// Stop ends the tween: its progress is 1 from now on.
func (t *Tween) Stop() { t.at = time.Time{} }

// Running reports whether the tween has started and not finished.
func (t *Tween) Running() bool { return !t.at.IsZero() }

// RunningAt reports whether the tween runs at now.
func (t *Tween) RunningAt(now time.Time) bool {
	return !t.at.IsZero() && !Reduced() && now.Before(t.at.Add(t.dur))
}

// Progress is the tween's eased progress, 0 to 1 (1 once done or never
// started). While it runs it asks for the next frame.
func (t *Tween) Progress(gtx layout.Context) float32 {
	if t.at.IsZero() || Reduced() {
		t.at = time.Time{}
		return 1
	}
	p := float32(gtx.Now.Sub(t.at)) / float32(t.dur)
	if p >= 1 || t.dur <= 0 {
		t.at = time.Time{}
		return 1
	}
	Invalidate(gtx)
	c := t.Curve
	if c == nil {
		c = EaseOut
	}
	return c(max(0, p))
}

// Store keeps animation state by key (typically a widget state pointer
// such as *widget.Bool), so components can animate without their callers
// allocating animation state. The zero Store is ready to use. It is not
// safe for concurrent use: use it from the UI goroutine.
type Store struct {
	values map[any]*Value
}

// Value returns the Value kept for key, making it on first use.
func (s *Store) Value(key any) *Value {
	if s.values == nil {
		s.values = map[any]*Value{}
	}
	v := s.values[key]
	if v == nil {
		v = new(Value)
		s.values[key] = v
	}
	return v
}

// Forget drops the state kept for key (a widget that is gone).
func (s *Store) Forget(key any) { delete(s.values, key) }

// Len is how many keys the store holds.
func (s *Store) Len() int { return len(s.values) }
