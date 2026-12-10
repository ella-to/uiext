package animation

import (
	"math"
	"time"

	"gioui.org/layout"
)

// Spring moves a value toward a target like a mass on a damped spring:
// it keeps its velocity when the target changes mid-flight and can start
// from a finger's fling, so things let go after a drag settle naturally.
// The zero Spring starts at the first target it is given and uses
// SpringDefault's constants.
//
//	var s animation.Spring
//	x := s.Animate(gtx, target) // each frame
//	s.Fling(velocity)            // when a drag is let go, in units a second
type Spring struct {
	// Stiffness pulls toward the target, Damping slows the motion, Mass
	// resists both. Zero values take SpringDefault's.
	Stiffness, Damping, Mass float32
	// Rest is how close (and slow) the value must be to stop; zero is
	// 0.001 of a unit.
	Rest float32

	x, v, target float32
	last         time.Time
	set, moving  bool
}

// SpringDefault is a quick spring that barely overshoots, close to the
// phones' own system springs. SpringBouncy overshoots and rings a little;
// SpringGentle settles slowly.
var (
	SpringDefault = Spring{Stiffness: 380, Damping: 34, Mass: 1}
	SpringBouncy  = Spring{Stiffness: 300, Damping: 14, Mass: 1}
	SpringGentle  = Spring{Stiffness: 120, Damping: 20, Mass: 1}
)

// Animate returns the value at the frame's time, moving toward target.
// While it moves it asks for the next frame.
func (s *Spring) Animate(gtx layout.Context, target float32) float32 {
	now := gtx.Now
	if !s.set {
		s.x, s.target, s.last, s.set = target, target, now, true
		return s.x
	}
	if target != s.target {
		s.target, s.moving = target, true
	}
	if Reduced() {
		s.x, s.v, s.moving, s.last = s.target, 0, false, now
		return s.x
	}
	if !s.moving {
		s.last = now
		return s.x
	}
	// A long gap (the spring was at rest, the app paused) counts as one
	// frame, so a fling starts from where the value is.
	dt := min(float32(now.Sub(s.last).Seconds()), 1.0/20)
	s.last = now
	if dt <= 0 {
		Invalidate(gtx)
		return s.x
	}
	k, c, m := s.constants()
	// Integrate in small fixed steps for stability.
	const step = 1.0 / 240
	for dt > 0 {
		h := min(dt, step)
		a := (-k*(s.x-s.target) - c*s.v) / m
		s.v += a * h
		s.x += s.v * h
		dt -= h
	}
	rest := s.Rest
	if rest == 0 {
		rest = 0.001
	}
	if abs(s.x-s.target) < rest && abs(s.v) < rest*10 {
		s.x, s.v, s.moving = s.target, 0, false
	} else {
		Invalidate(gtx)
	}
	return s.x
}

func (s *Spring) constants() (k, c, m float32) {
	k, c, m = s.Stiffness, s.Damping, s.Mass
	if k == 0 {
		k = SpringDefault.Stiffness
	}
	if c == 0 {
		c = SpringDefault.Damping
	}
	if m == 0 {
		m = 1
	}
	return
}

// Set jumps to x, at rest.
func (s *Spring) Set(x float32) { s.x, s.target, s.v, s.set, s.moving = x, x, 0, true, false }

// Fling gives the value a velocity (units a second), as a finger let go
// mid-swipe does; the spring carries it toward the target from there.
func (s *Spring) Fling(v float32) { s.v, s.moving = v, true }

// Value is the current value, without advancing.
func (s *Spring) Value() float32 { return s.x }

// Velocity is the current velocity, units a second.
func (s *Spring) Velocity() float32 { return s.v }

// Moving reports whether the spring has yet to settle.
func (s *Spring) Moving() bool { return s.moving }

func abs(v float32) float32 { return float32(math.Abs(float64(v))) }
