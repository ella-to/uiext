// Package gesturex holds the interactions uiext's components share:
// swipes that follow a finger and decide on release (drag a sheet down to
// dismiss it, swipe a screen back from its edge), long presses, presses
// held for a while, taps anywhere in a text field's box, keyboard
// shortcuts, and blocking input while things move.
package gesturex

import (
	"time"

	"gioui.org/gesture"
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
//	var sw gesturex.Swipe // Axis: gesture.Vertical, to drag a sheet down
//	if sw.Update(gtx, float32(sheetHeight)) { close() }
//	sw.Add(gtx.Ops) // inside a clip of the grip area
//	offset := sw.Offset // move the sheet down by it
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
	// through whatever the distance; zero is 900.
	Fling unit.Dp
	// Slop is how far the finger moves before the swipe takes over; zero
	// uses Gio's touch slop.
	Slop unit.Dp

	drag gesture.Drag
	// Offset is how far the finger has moved in the swipe's direction, in
	// pixels (never negative), or where the spring back is.
	Offset float32
	// Speed is the finger's last speed in the swipe's direction, px/s.
	Speed float32

	active    bool
	startX    float32
	lastX     float32
	lastT     time.Time
	returning bool
	retFrom   float32
	retStart  time.Time
	// Done is the offset, as a fraction of the extent, where the last
	// swipe that went through was let go: start the closing animation
	// from there.
	Done float32
}

// Add registers the swipe's input area: the current clip.
func (s *Swipe) Add(ops *op.Ops) { s.drag.Add(ops) }

// Active reports whether a finger is swiping, or the spring back runs.
func (s *Swipe) Active() bool { return (s.active || s.returning) && s.Offset > 0 }

// Dragging reports whether a finger is down.
func (s *Swipe) Dragging() bool { return s.active }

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
	for {
		e, ok := s.drag.Update(gtx.Metric, gtx.Source, s.Axis)
		if !ok {
			break
		}
		pos := e.Position.X
		if s.Axis == gesture.Vertical {
			pos = e.Position.Y
		}
		switch e.Kind {
		case pointer.Press:
			s.active, s.returning = true, false
			s.startX, s.lastX, s.lastT, s.Speed, s.Offset = pos, pos, gtx.Now, 0, 0
		case pointer.Drag:
			if !s.active {
				continue
			}
			d := dir * (pos - s.startX)
			if slop := float32(gtx.Dp(s.Slop)); s.Offset == 0 && d < slop {
				d = 0
			}
			s.Offset = max(0, d)
			if dt := gtx.Now.Sub(s.lastT).Seconds(); dt > 0 {
				s.Speed = dir * float32(float64(pos-s.lastX)/dt)
			}
			s.lastX, s.lastT = pos, gtx.Now
		case pointer.Release, pointer.Cancel:
			if !s.active {
				continue
			}
			s.active = false
			if e.Kind == pointer.Release && s.Offset > 0 && (s.Offset > extent*threshold || s.Speed > float32(fling)*gtx.Metric.PxPerDp) {
				s.Done = s.Fraction(extent)
				s.Offset = 0
				through = true
			} else if s.Offset > 0 {
				s.returning, s.retFrom, s.retStart = true, s.Offset, gtx.Now
			}
		}
	}
	if s.returning {
		p := animation.EaseOut(animation.Progress(s.retStart, gtx.Now, animation.Quick))
		s.Offset = s.retFrom * (1 - p)
		if p >= 1 {
			s.returning, s.Offset = false, 0
		}
	}
	if s.active || s.returning {
		animation.Invalidate(gtx)
	}
	return through
}

// Reset forgets the swipe in progress.
func (s *Swipe) Reset() {
	s.active, s.returning, s.Offset, s.Speed = false, false, 0, 0
}
