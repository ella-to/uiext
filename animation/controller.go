package animation

import (
	"image/color"
	"time"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
)

// Animation is a timed animation with the usual controls: a delay before
// it starts, a curve, repeats (or forever), and reversing on alternate
// runs. Start it, then read Value each frame.
//
//	pulse := animation.Animation{Duration: time.Second, Repeat: animation.Forever, Reverse: true}
//	pulse.Start(gtx.Now)
//	scale := animation.Lerp(1, 1.08, pulse.Value(gtx))
type Animation struct {
	Duration time.Duration
	Delay    time.Duration
	// Curve eases each run; nil is EaseOut (EaseInOut suits repeats).
	Curve Curve
	// Repeat is how many more runs follow the first; Forever never stops.
	Repeat int
	// Reverse runs every other run backward (1 to 0): a yoyo.
	Reverse bool

	start   time.Time
	running bool
	done    bool
}

// Forever repeats an animation until it is stopped.
const Forever = -1

// Start (re)starts the animation at now.
func (a *Animation) Start(now time.Time) { a.start, a.running, a.done = now, true, false }

// Stop ends the animation where it is; Value stays at its last value.
func (a *Animation) Stop() { a.running = false }

// Running reports whether the animation has started and not ended.
func (a *Animation) Running() bool { return a.running }

// Finished reports, once, that the animation ended on its own this frame.
func (a *Animation) Finished() bool {
	d := a.done
	a.done = false
	return d
}

// Value is the animation's eased value at the frame's time: 0 before it
// starts and during its delay, 1 at the end of a forward run. While it
// runs it asks for the next frame.
func (a *Animation) Value(gtx layout.Context) float32 {
	return a.at(gtx, true)
}

// At is the value at now, without asking for frames.
func (a *Animation) At(now time.Time) float32 {
	return a.at(layout.Context{Now: now}, false)
}

func (a *Animation) at(gtx layout.Context, live bool) float32 {
	curve := a.Curve
	if curve == nil {
		curve = EaseOut
	}
	if a.start.IsZero() {
		return 0
	}
	runs := a.Repeat + 1
	total := time.Duration(runs) * a.Duration
	if a.Repeat == Forever {
		total = 0
	}
	if Reduced() || a.Duration <= 0 {
		if live && a.running {
			a.running, a.done = false, true
		}
		return a.final(curve)
	}
	el := gtx.Now.Sub(a.start) - a.Delay
	if el < 0 {
		if live && a.running {
			gtx.Execute(invalidateAt(a.start.Add(a.Delay)))
		}
		return 0
	}
	if total > 0 && el >= total {
		if live && a.running {
			a.running, a.done = false, true
		}
		return a.final(curve)
	}
	run := int(el / a.Duration)
	p := float32(el%a.Duration) / float32(a.Duration)
	v := curve(p)
	if a.Reverse && run%2 == 1 {
		v = curve(1 - p)
	}
	if live && a.running {
		Invalidate(gtx)
	}
	return v
}

// final is the value after the last run.
func (a *Animation) final(curve Curve) float32 {
	if a.Reverse && a.Repeat != Forever && a.Repeat%2 == 1 {
		return curve(0)
	}
	return curve(1)
}

// Stagger is the delay of the i-th of a group of items animated one after
// another, step apart (a list's rows rising in turn).
func Stagger(i int, step time.Duration) time.Duration { return time.Duration(i) * step }

// Keyframe is a value at a point (0 to 1) of an animation; Curve eases the
// way to it from the previous keyframe (nil is Linear).
type Keyframe struct {
	At    float32
	Value float32
	Curve Curve
}

// Keyframes is a value that passes through keyframes, ordered by At.
type Keyframes []Keyframe

// At is the value at progress t (0 to 1).
func (k Keyframes) At(t float32) float32 {
	if len(k) == 0 {
		return 0
	}
	if t <= k[0].At {
		return k[0].Value
	}
	for i := 1; i < len(k); i++ {
		if t <= k[i].At {
			a, b := k[i-1], k[i]
			span := b.At - a.At
			if span <= 0 {
				return b.Value
			}
			c := b.Curve
			if c == nil {
				c = Linear
			}
			return Lerp(a.Value, b.Value, c((t-a.At)/span))
		}
	}
	return k[len(k)-1].Value
}

// Glide is Value for any type that can be interpolated: a colour, a
// point, a rectangle. Set Lerp (LerpColor and LerpPoint are ready), then
// call Animate each frame.
//
//	bg := animation.Glide[color.NRGBA]{Lerp: animation.LerpColor}
//	c := bg.Animate(gtx, target, animation.Quick)
type Glide[T comparable] struct {
	Lerp  func(a, b T, t float32) T
	Curve Curve

	from, to T
	start    time.Time
	dur      time.Duration
	set      bool
}

// Animate returns the value at the frame's time, moving toward target over
// dur whenever target changes.
func (g *Glide[T]) Animate(gtx layout.Context, target T, dur time.Duration) T {
	now := gtx.Now
	if !g.set {
		g.from, g.to, g.set = target, target, true
	}
	if target != g.to {
		g.from, g.to, g.start, g.dur = g.at(now), target, now, dur
	}
	if g.dur > 0 && !Reduced() && now.Before(g.start.Add(g.dur)) {
		Invalidate(gtx)
	}
	return g.at(now)
}

func (g *Glide[T]) at(now time.Time) T {
	c := g.Curve
	if c == nil {
		c = EaseOut
	}
	p := Progress(g.start, now, g.dur)
	if p >= 1 || g.Lerp == nil {
		return g.to
	}
	return g.Lerp(g.from, g.to, c(p))
}

// LerpColor blends colours, alpha included.
func LerpColor(a, b color.NRGBA, t float32) color.NRGBA {
	m := func(x, y uint8) uint8 { return uint8(float32(x) + (float32(y)-float32(x))*t + .5) }
	return color.NRGBA{R: m(a.R, b.R), G: m(a.G, b.G), B: m(a.B, b.B), A: m(a.A, b.A)}
}

// LerpPoint interpolates points.
func LerpPoint(a, b f32.Point, t float32) f32.Point {
	return f32.Pt(Lerp(a.X, b.X, t), Lerp(a.Y, b.Y, t))
}

func invalidateAt(t time.Time) op.InvalidateCmd { return op.InvalidateCmd{At: t} }
