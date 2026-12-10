// Package gesturex holds the interactions uiext's components share:
// swipes that follow a finger and decide on release (drag a sheet down to
// dismiss it, swipe a screen back from its edge), long presses, presses
// held for a while, taps anywhere in a text field's box, keyboard
// shortcuts, and blocking input while things move.
package gesturex

import (
	"time"

	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"ella.to/uiext/animation"
)

// Swipe follows a finger along one axis in one direction and decides,
// when it lets go, whether the swipe goes through: past Threshold of the
// extent, or flicked faster than Fling. Short of that it springs back by
// itself.
//
// It takes the finger only once it has moved Slop the swipe's way: a tap,
// or a finger that wobbles, still reaches the buttons under the swipe's
// area (a sheet's close button in its grip).
//
//	var sw gesturex.Swipe // Axis: gesture.Vertical, to drag a sheet down
//	if sw.Update(gtx, float32(sheetHeight)) { close() }
//	sw.Origin = float32(sheetTop) // the area moves with the swipe
//	sw.Add(gtx.Ops)               // inside a clip of the grip area
//	offset := sw.Offset           // move the sheet down by it
type Swipe struct {
	Axis gesture.Axis
	// Negative swipes toward the origin (up, or left) instead of away.
	Negative bool
	// FollowText flips a horizontal swipe in right-to-left locales: a
	// swipe "back" runs right to left there.
	FollowText bool
	// Threshold is the fraction of the extent past which a release goes
	// through; zero is 1/3.
	Threshold float32
	// Fling is the speed (dp per second) past which a release goes
	// through whatever the distance; zero is 900, and a negative Fling
	// leaves it to the distance alone.
	Fling unit.Dp
	// Slop is how far the finger moves the swipe's way before the swipe
	// takes it; zero is 8 dp.
	Slop unit.Dp
	// Origin is where the input area is along the axis, in a space that
	// doesn't move with it (the window). Set it before Add when the area
	// moves with the swipe, as a sheet's grip does: the finger is then
	// followed where it is on the screen, not where the moving area makes
	// it seem.
	Origin float32

	// Offset is how far the finger has moved in the swipe's direction, in
	// pixels (never negative), or where the spring back is.
	Offset float32
	// Speed is the finger's speed in the swipe's direction over its last
	// moments, px/s.
	Speed float32
	// Done is the offset, as a fraction of the extent, where the last
	// swipe that went through was let go: start the closing animation
	// from there.
	Done float32

	at        float32 // Origin when the area was last added: the space events arrive in
	pressed   bool    // a finger is down on the area
	started   bool    // ...and has moved Slop: the swipe follows it
	pid       pointer.ID
	start     float32 // where the swipe counts from, on the screen
	cross     float32 // where the finger went down, across the axis
	base      float32 // the offset when the finger went down (caught mid-spring)
	samples   [16]sample
	n         int
	returning bool
	spring    animation.Spring
}

type sample struct {
	t   time.Duration
	pos float32
}

// Add registers the swipe's input area: the current clip. Taps pass
// through it to what is under.
func (s *Swipe) Add(ops *op.Ops) {
	s.at = s.Origin
	defer pointer.PassOp{}.Push(ops).Pop()
	event.Op(ops, s)
}

// Active reports whether a finger is swiping, or the spring back runs.
func (s *Swipe) Active() bool { return (s.started || s.returning) && s.Offset > 0 }

// Dragging reports whether a finger is swiping.
func (s *Swipe) Dragging() bool { return s.started }

// Fraction is Offset as a fraction of extent.
func (s *Swipe) Fraction(extent float32) float32 {
	if extent <= 0 {
		return 0
	}
	return max(0, min(1, s.Offset/extent))
}

// Update follows the finger. extent is the size along the axis that a
// full swipe covers (the sheet's height, the screen's width). It reports
// true once, when the finger lets go and the swipe goes through; then
// Done holds where it was let go (0 to 1) and Offset is reset.
func (s *Swipe) Update(gtx layout.Context, extent float32) bool {
	through := false
	dir := float32(1)
	if s.Negative {
		dir = -1
	}
	if s.FollowText && s.Axis == gesture.Horizontal && gtx.Locale.Direction.Progression() == system.TowardOrigin {
		dir = -dir
	}
	threshold := s.Threshold
	if threshold == 0 {
		threshold = 1.0 / 3
	}
	fling := s.Fling
	if fling == 0 {
		fling = 900
	}
	slop := s.Slop
	if slop == 0 {
		slop = 8
	}
	slopPx := float32(gtx.Dp(slop))
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: s, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel})
		if !ok {
			break
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		// Events arrive in the area's space as it was last frame; add
		// where it was then, so a moving area doesn't move the finger.
		pos, cross := e.Position.X, e.Position.Y
		if s.Axis == gesture.Vertical {
			pos, cross = cross, pos
		}
		pos += s.at
		t := e.Time
		if t == 0 {
			t = time.Duration(gtx.Now.UnixNano())
		}
		switch e.Kind {
		case pointer.Press:
			if s.pressed || (e.Source == pointer.Mouse && e.Buttons != pointer.ButtonPrimary) {
				continue
			}
			s.pressed, s.started, s.pid = true, false, e.PointerID
			s.start, s.cross, s.base = pos, cross, s.Offset
			s.returning = false // a finger catches the sheet springing back
			s.n = 0
		case pointer.Drag:
			if !s.pressed || e.PointerID != s.pid {
				continue
			}
			d := dir * (pos - s.start)
			if !s.started {
				if side := abs(cross - s.cross); side > slopPx && side > abs(d) {
					s.pressed = false // a sideways move: not this swipe
					s.resume(gtx)
					continue
				}
				if d < slopPx {
					continue
				}
				// Taken: from here what was under the finger stays under it,
				// as when it went down.
				s.started = true
				gtx.Execute(pointer.GrabCmd{Tag: s, ID: e.PointerID})
			}
			s.Offset = max(0, s.base+d)
			s.record(t, pos)
		case pointer.Release, pointer.Cancel:
			if !s.pressed || e.PointerID != s.pid {
				continue
			}
			s.pressed = false
			if !s.started {
				s.resume(gtx) // a tap: it went to what is under
				continue
			}
			s.started = false
			s.Speed = dir * s.velocity(t)
			flung := fling > 0 && s.Speed > float32(gtx.Dp(fling))
			if e.Kind == pointer.Release && s.Offset > 0 && (s.Offset >= extent*threshold || flung) {
				s.Done = s.Fraction(extent)
				s.Offset = 0
				through = true
			} else {
				s.resume(gtx)
			}
		}
	}
	if s.returning {
		s.Offset = max(0, s.spring.Animate(gtx, 0))
		if !s.spring.Moving() {
			s.returning, s.Offset = false, 0
		}
	}
	if s.started || s.returning {
		animation.Invalidate(gtx)
	}
	return through
}

// resume springs the offset back to zero from where it is, carrying the
// finger's speed.
func (s *Swipe) resume(gtx layout.Context) {
	if s.Offset <= 0 {
		s.returning = false
		return
	}
	s.returning = true
	s.spring = animation.Spring{Stiffness: 320, Damping: 36, Mass: 1, Rest: 0.5}
	s.spring.Set(s.Offset)
	s.spring.Fling(s.Speed)
	animation.Invalidate(gtx)
}

// record keeps the finger's last positions, for its speed.
func (s *Swipe) record(t time.Duration, pos float32) {
	if s.n == len(s.samples) {
		copy(s.samples[:], s.samples[1:])
		s.n--
	}
	s.samples[s.n] = sample{t, pos}
	s.n++
}

// velocity is the finger's speed over its last 100 ms, px/s: zero when it
// rested before letting go.
func (s *Swipe) velocity(now time.Duration) float32 {
	if s.n < 2 {
		return 0
	}
	last := s.samples[s.n-1]
	if now-last.t > 100*time.Millisecond {
		return 0
	}
	first := last
	for i := s.n - 2; i >= 0 && last.t-s.samples[i].t <= 100*time.Millisecond; i-- {
		first = s.samples[i]
	}
	dt := (last.t - first.t).Seconds()
	if dt <= 0 {
		return 0
	}
	return float32(float64(last.pos-first.pos) / dt)
}

// Reset forgets the swipe in progress.
func (s *Swipe) Reset() {
	s.pressed, s.started, s.returning, s.Offset, s.Speed, s.n = false, false, false, 0, 0, 0
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
