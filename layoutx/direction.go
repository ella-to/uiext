// Package layoutx extends gioui.org/layout with layouts that follow the
// reading direction and with the small layouts every screen needs.
//
// Gio's own Flex, Inset, Direction and Stack always run left to right. The
// types here take start and end instead of left and right and resolve them
// against gtx.Locale.Direction at layout time, so one layout serves both
// left-to-right and right-to-left languages (set gtx.Locale from an
// i18n.Language at the start of each frame):
//
//	layoutx.Row{Alignment: layout.Middle}.Layout(gtx, // icon then label, from the start
//		layout.Rigid(icon),
//		layout.Flexed(1, label),
//	)
//	layoutx.Inset{Start: 16, End: 8}.Layout(gtx, w)
//	layoutx.TopEnd.Layout(gtx, closeButton)
package layoutx

import (
	"image"

	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// rtl reports whether gtx lays out right to left.
func rtl(gtx layout.Context) bool {
	return gtx.Locale.Direction.Progression() == system.TowardOrigin
}

// Flex is layout.Flex that follows the reading direction: in
// right-to-left locales a horizontal flex runs from the right (the first
// child sits at the reading start), and a vertical flex's Start and End
// cross alignments hug the right and left edges.
//
// Unlike layout.Flex, a cross alignment other than Start is honoured even
// when the constraints have a cross minimum (a row in a box of fixed
// height): children are laid out without that minimum and the flex is
// placed within it by the alignment, so Row{Alignment: layout.Middle}
// centres its children in a fixed-height bar.
type Flex layout.Flex

// Row is a horizontal Flex.
type Row = Flex

// Layout lays out children as layout.Flex does, from the reading start.
func (f Flex) Layout(gtx layout.Context, children ...layout.FlexChild) layout.Dimensions {
	lf := layout.Flex(f)
	if rtl(gtx) {
		if lf.Axis == layout.Horizontal {
			if len(children) > 1 {
				rev := make([]layout.FlexChild, len(children))
				for i, c := range children {
					rev[len(children)-1-i] = c
				}
				children = rev
			}
			switch lf.Spacing {
			case layout.SpaceEnd:
				lf.Spacing = layout.SpaceStart
			case layout.SpaceStart:
				lf.Spacing = layout.SpaceEnd
			}
		} else {
			switch lf.Alignment {
			case layout.Start:
				lf.Alignment = layout.End
			case layout.End:
				lf.Alignment = layout.Start
			}
		}
	}
	crossMin := gtx.Constraints.Min.Y
	if lf.Axis == layout.Vertical {
		crossMin = gtx.Constraints.Min.X
	}
	if crossMin == 0 || lf.Alignment == layout.Start {
		return lf.Layout(gtx, children...)
	}
	// Lay out without the cross minimum, then place the result in it.
	cg := gtx
	if lf.Axis == layout.Horizontal {
		cg.Constraints.Min.Y = 0
	} else {
		cg.Constraints.Min.X = 0
	}
	m := op.Record(gtx.Ops)
	d := lf.Layout(cg, children...)
	call := m.Stop()
	cross := d.Size.Y
	if lf.Axis == layout.Vertical {
		cross = d.Size.X
	}
	off := 0
	if cross < crossMin {
		switch lf.Alignment {
		case layout.Middle, layout.Baseline:
			off = (crossMin - cross) / 2
		case layout.End:
			off = crossMin - cross
		}
	}
	pt := image.Pt(0, off)
	if lf.Axis == layout.Vertical {
		pt = image.Pt(off, 0)
	}
	st := op.Offset(pt).Push(gtx.Ops)
	call.Add(gtx.Ops)
	st.Pop()
	if lf.Axis == layout.Horizontal {
		h := max(cross, crossMin)
		d.Baseline += h - off - cross // baselines count from the bottom
		d.Size.Y = h
	} else {
		d.Size.X = max(d.Size.X, crossMin)
	}
	return d
}

// Inset is layout.Inset with start and end instead of left and right.
type Inset struct {
	Top, Bottom, Start, End unit.Dp
}

// UniformInset is an Inset of v on every side.
func UniformInset(v unit.Dp) Inset { return Inset{v, v, v, v} }

// Symmetric is an Inset of v vertically and h horizontally.
func Symmetric(v, h unit.Dp) Inset { return Inset{Top: v, Bottom: v, Start: h, End: h} }

// Resolve is the layout.Inset for gtx's direction.
func (in Inset) Resolve(gtx layout.Context) layout.Inset {
	l, r := in.Start, in.End
	if rtl(gtx) {
		l, r = r, l
	}
	return layout.Inset{Top: in.Top, Bottom: in.Bottom, Left: l, Right: r}
}

// Layout lays w out inset.
func (in Inset) Layout(gtx layout.Context, w layout.Widget) layout.Dimensions {
	return in.Resolve(gtx).Layout(gtx, w)
}

// Direction is a position in a box, with start and end instead of west
// and east.
type Direction uint8

const (
	TopStart Direction = iota
	Top
	TopEnd
	Start
	Center
	End
	BottomStart
	Bottom
	BottomEnd
)

// Resolve is the layout.Direction for gtx's direction.
func (d Direction) Resolve(gtx layout.Context) layout.Direction {
	r := rtl(gtx)
	pick := func(ltr, rtlDir layout.Direction) layout.Direction {
		if r {
			return rtlDir
		}
		return ltr
	}
	switch d {
	case TopStart:
		return pick(layout.NW, layout.NE)
	case Top:
		return layout.N
	case TopEnd:
		return pick(layout.NE, layout.NW)
	case Start:
		return pick(layout.W, layout.E)
	case End:
		return pick(layout.E, layout.W)
	case BottomStart:
		return pick(layout.SW, layout.SE)
	case Bottom:
		return layout.S
	case BottomEnd:
		return pick(layout.SE, layout.SW)
	}
	return layout.Center
}

// Layout lays w out at d within the constraints, as layout.Direction does.
func (d Direction) Layout(gtx layout.Context, w layout.Widget) layout.Dimensions {
	return d.Resolve(gtx).Layout(gtx, w)
}

// Stack is layout.Stack with a reading-direction alignment.
type Stack struct {
	Alignment Direction
}

// Layout lays out children as layout.Stack does.
func (s Stack) Layout(gtx layout.Context, children ...layout.StackChild) layout.Dimensions {
	return layout.Stack{Alignment: s.Alignment.Resolve(gtx)}.Layout(gtx, children...)
}

// Mirror maps an x coordinate within a box of width w to its mirror image
// in right-to-left locales (for things drawn by hand at a position).
func Mirror(gtx layout.Context, x, w, boxWidth int) int {
	if rtl(gtx) {
		return boxWidth - x - w
	}
	return x
}
