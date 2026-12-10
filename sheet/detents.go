package sheet

import (
	"image"
	"math"
	"time"

	"gioui.org/gesture"
	"gioui.org/io/pointer"
	"gioui.org/op/clip"

	"ella.to/uiext/animation"
)

// Detent is a height a Bottom sheet rests at: a share of the height
// available to sheets (0.5 is half, 1 is as tall as sheets go), or
// DetentFit for the height of the sheet's content.
type Detent float32

// DetentFit rests the sheet at its content's own height.
const DetentFit Detent = 0

// Common detents.
var (
	// PeekHalfFull rests at a peek, half, and full height, as maps and
	// music players do.
	PeekHalfFull = []Detent{0.22, 0.5, 1}
	// HalfFull rests at half and full height.
	HalfFull = []Detent{0.5, 1}
)

// detents is the drag and the springy height of a sheet with detents.
type detents struct {
	drag     gesture.Drag
	dragging bool
	y0, h0   float32 // where the drag started and the height then
	h        float32 // the height while dragging
	lastY    float32
	lastT    time.Time
	vel      float32 // px a second, positive downward
	spring   animation.Spring
	set      bool
	top      float32 // the panel's top on the screen when the grip was registered
	from     int     // the detent when the drag started
}

// Detent is the index of the detent the sheet rests at (or is heading to).
func (s *Sheet) Detent() int { return s.detent }

// SetDetent moves the sheet to detent i of Detents, springing there.
func (s *Sheet) SetDetent(i int) {
	if i >= 0 && i < len(s.Detents) {
		s.detent = i
	}
}

// Freeze holds the sheet where it is: it cannot be dragged, and the
// scrim, the close button and Back do not close it; its content stays
// usable (a form while it saves, a step that must be finished).
func (s *Sheet) Freeze() { s.Frozen = true }

// Unfreeze lets a frozen sheet be dragged and closed again.
func (s *Sheet) Unfreeze() { s.Frozen = false }

// heights is each detent's height in pixels, given the most a sheet may
// be (maxH) and the content's natural height.
func (s *Sheet) heights(maxH int, natural func() int) []float32 {
	hs := make([]float32, len(s.Detents))
	fit := -1
	for i, d := range s.Detents {
		if d <= 0 {
			if fit < 0 {
				fit = min(natural(), maxH)
			}
			hs[i] = float32(fit)
			continue
		}
		hs[i] = float32(maxH) * min(float32(d), 1)
	}
	return hs
}

// updateDetents follows a finger on the grip and, let go, picks the
// detent to rest at, or closes the sheet. Detents are lowest first. It
// returns the height to draw.
func (s *Sheet) updateDetents(gtx C, hs []float32, maxH int, live bool) float32 {
	d := &s.det
	target := hs[s.detent]
	if !d.set {
		d.spring = animation.SpringDefault
		d.spring.Set(target)
		d.set = true
	}
	canDrag := live && !s.Frozen
	for canDrag {
		e, ok := d.drag.Update(gtx.Metric, gtx.Source, gesture.Vertical)
		if !ok {
			break
		}
		// Events come in the panel's space as it was last frame: on the
		// screen, the finger is that much lower.
		y := e.Position.Y + d.top
		switch e.Kind {
		case pointer.Press:
			d.dragging, d.y0, d.h0, d.h = true, y, d.spring.Value(), d.spring.Value()
			d.from = s.detent
			d.lastY, d.lastT, d.vel = y, gtx.Now, 0
		case pointer.Drag:
			if !d.dragging {
				continue
			}
			h := d.h0 - (y - d.y0)
			if top := float32(maxH); h > top { // resist past the top
				h = top + (h-top)*0.2
			}
			d.h = max(h, 0)
			if dt := gtx.Now.Sub(d.lastT).Seconds(); dt > 0 {
				d.vel = float32(float64(y-d.lastY) / dt)
			}
			d.lastY, d.lastT = y, gtx.Now
		case pointer.Release, pointer.Cancel:
			if !d.dragging {
				continue
			}
			d.dragging = false
			// A flick moves one detent its way (closing from the lowest);
			// a slower release settles on the nearest detent, or closes
			// when pulled below half the lowest.
			fling := float32(gtx.Dp(800))
			best, closeIt := 0, false
			switch {
			case d.vel > fling: // down
				best = d.from - 1
				closeIt = best < 0
			case d.vel < -fling: // up
				best = min(d.from+1, len(hs)-1)
			default:
				closeIt = d.h < hs[0]*0.5
				for i, h := range hs {
					if math.Abs(float64(h-d.h)) < math.Abs(float64(hs[best]-d.h)) {
						best = i
					}
				}
			}
			if closeIt && !s.Persistent && e.Kind == pointer.Release {
				d.spring.Set(d.h)
				s.closed = true
				s.closeFrom(gtx.Now, 1)
				return d.h
			}
			best = max(best, 0)
			s.detent = best
			d.spring.Set(d.h)
			d.spring.Fling(-d.vel)
		}
	}
	if d.dragging {
		animation.Invalidate(gtx)
		return d.h
	}
	if !live {
		return d.spring.Value() // closing: the height holds while it slides away
	}
	return d.spring.Animate(gtx, target)
}

// detentGrip registers the strip at the top of the panel (r, in the
// panel's space) that drags it; taps pass through to the header.
func (s *Sheet) detentGrip(gtx C, r image.Rectangle) {
	defer clip.Rect(r).Push(gtx.Ops).Pop()
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	s.det.drag.Add(gtx.Ops)
}
