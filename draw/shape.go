package draw

import (
	"image"
	"image/color"
	"math"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

// Corners are the radii of a rounded rectangle's corners, in pixels. NW is
// the top left corner; in right-to-left layouts use Mirror to swap sides.
type Corners struct{ NW, NE, SE, SW int }

// Uniform makes Corners with all four radii r.
func Uniform(r int) Corners { return Corners{r, r, r, r} }

// Top makes Corners rounded on top only (bottom sheets, tab heads).
func Top(r int) Corners { return Corners{NW: r, NE: r} }

// Bottom makes Corners rounded at the bottom only.
func Bottom(r int) Corners { return Corners{SE: r, SW: r} }

// Mirror swaps the left and right corners.
func (c Corners) Mirror() Corners { return Corners{NW: c.NE, NE: c.NW, SE: c.SW, SW: c.SE} }

// clampTo keeps every radius within half of r's shorter side, so that a
// "pill" radius larger than the shape still draws a stadium.
func (c Corners) clampTo(r image.Rectangle) Corners {
	m := min(r.Dx(), r.Dy()) / 2
	return Corners{min(c.NW, m), min(c.NE, m), min(c.SE, m), min(c.SW, m)}
}

// RRect is the clip shape of r with corners c (clamped to fit).
func RRect(r image.Rectangle, c Corners) clip.RRect {
	c = c.clampTo(r)
	return clip.RRect{Rect: r, NW: c.NW, NE: c.NE, SE: c.SE, SW: c.SW}
}

// Rect is the rectangle of size sz at the origin.
func Rect(sz image.Point) image.Rectangle { return image.Rectangle{Max: sz} }

// Fill paints r rounded by radius (pixels; clamped to a stadium) in c.
func Fill(gtx layout.Context, r image.Rectangle, radius int, c color.NRGBA) {
	FillCorners(gtx, r, Uniform(radius), c)
}

// FillCorners paints r with per-corner radii in c.
func FillCorners(gtx layout.Context, r image.Rectangle, cs Corners, c color.NRGBA) {
	if c.A == 0 || r.Empty() {
		return
	}
	paint.FillShape(gtx.Ops, c, RRect(r, cs).Op(gtx.Ops))
}

// Stroke outlines r rounded by radius, width pixels wide, in c.
func Stroke(gtx layout.Context, r image.Rectangle, radius int, width float32, c color.NRGBA) {
	StrokeCorners(gtx, r, Uniform(radius), width, c)
}

// StrokeCorners outlines r with per-corner radii.
func StrokeCorners(gtx layout.Context, r image.Rectangle, cs Corners, width float32, c color.NRGBA) {
	if c.A == 0 || r.Empty() || width <= 0 {
		return
	}
	paint.FillShape(gtx.Ops, c, clip.Stroke{Path: RRect(r, cs).Path(gtx.Ops), Width: width}.Op())
}

// Gradient is a linear gradient between two colours. Angle picks the
// direction: Diagonal runs from the top left to the bottom right (the
// default), Horizontal from left to right, Vertical from top to bottom.
type Gradient struct {
	From, To  color.NRGBA
	Direction GradientDirection
}

// GradientDirection is the axis of a Gradient.
type GradientDirection uint8

const (
	Diagonal GradientDirection = iota
	Horizontal
	Vertical
)

// IsZero reports whether g has no colours (draw a solid colour instead).
func (g Gradient) IsZero() bool { return g.From == (color.NRGBA{}) && g.To == (color.NRGBA{}) }

// FillGradient paints the clip shape rr with g across rr's rectangle.
func FillGradient(gtx layout.Context, rr clip.RRect, g Gradient) {
	r := rr.Rect
	defer rr.Push(gtx.Ops).Pop()
	lg := paint.LinearGradientOp{Color1: g.From, Color2: g.To}
	switch g.Direction {
	case Horizontal:
		lg.Stop1 = f32.Pt(float32(r.Min.X), float32(r.Min.Y))
		lg.Stop2 = f32.Pt(float32(r.Max.X), float32(r.Min.Y))
	case Vertical:
		lg.Stop1 = f32.Pt(float32(r.Min.X), float32(r.Min.Y))
		lg.Stop2 = f32.Pt(float32(r.Min.X), float32(r.Max.Y))
	default:
		lg.Stop1 = f32.Pt(float32(r.Min.X), float32(r.Min.Y))
		lg.Stop2 = f32.Pt(float32(r.Max.X), float32(r.Max.Y))
	}
	lg.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

// Paint fills r with a gradient when g is set, else with the solid c.
func Paint(gtx layout.Context, r image.Rectangle, cs Corners, c color.NRGBA, g Gradient) {
	if !g.IsZero() {
		FillGradient(gtx, RRect(r, cs), g)
		return
	}
	FillCorners(gtx, r, cs, c)
}

// Circle paints a disc of diameter d at the origin.
func Circle(gtx layout.Context, d int, c color.NRGBA) {
	paint.FillShape(gtx.Ops, c, clip.Ellipse{Max: image.Pt(d, d)}.Op(gtx.Ops))
}

// Dot paints a disc of radius r centred on p (sub-pixel positions are
// rounded). Handy for round line caps.
func Dot(gtx layout.Context, p f32.Point, r float32, c color.NRGBA) {
	rect := image.Rect(int(p.X-r+.5), int(p.Y-r+.5), int(p.X+r+.5), int(p.Y+r+.5))
	if rect.Dx() < 1 {
		return
	}
	paint.FillShape(gtx.Ops, c, clip.Ellipse(rect).Op(gtx.Ops))
}

// FillAll paints the whole area of the constraints' maximum.
func FillAll(gtx layout.Context, c color.NRGBA) {
	if c.A == 0 {
		return
	}
	paint.FillShape(gtx.Ops, c, clip.Rect{Max: gtx.Constraints.Max}.Op())
}

// Scrim darkens the rectangle of size sz by a (0 to 1) with c's colour
// (black when c is zero), as behind modals and sliding screens.
func Scrim(gtx layout.Context, sz image.Point, c color.NRGBA, a float32) {
	if a <= 0 {
		return
	}
	if c == (color.NRGBA{}) {
		c = color.NRGBA{A: 255}
	}
	paint.FillShape(gtx.Ops, Fade(c, a), clip.Rect{Max: sz}.Op())
}

// HLine draws a hairline across the constraints' width (at least one
// pixel, thickness dp otherwise) and returns its size.
func HLine(gtx layout.Context, thickness unit.Dp, c color.NRGBA) layout.Dimensions {
	h := max(1, gtx.Dp(thickness))
	sz := image.Pt(gtx.Constraints.Max.X, h)
	paint.FillShape(gtx.Ops, c, clip.Rect{Max: sz}.Op())
	return layout.Dimensions{Size: sz}
}

// VLine draws a vertical hairline at x across the constraints' height.
func VLine(gtx layout.Context, x int, thickness unit.Dp, c color.NRGBA) {
	w := max(1, gtx.Dp(thickness))
	paint.FillShape(gtx.Ops, c, clip.Rect{Min: image.Pt(x, 0), Max: image.Pt(x+w, gtx.Constraints.Max.Y)}.Op())
}

// Record lays w out into a macro, so its size is known before it is drawn
// (to paint a background of that size first, centre it, animate it).
func Record(gtx layout.Context, w layout.Widget) (op.CallOp, layout.Dimensions) {
	m := op.Record(gtx.Ops)
	d := w(gtx)
	return m.Stop(), d
}

// Behind lays w out and draws bg, sized to w, under it. It is how most
// backgrounds in uiext are drawn: bg receives w's size.
func Behind(gtx layout.Context, w layout.Widget, bg func(gtx layout.Context, sz image.Point)) layout.Dimensions {
	call, d := Record(gtx, w)
	bg(gtx, d.Size)
	call.Add(gtx.Ops)
	return d
}

// Pt converts an integer point to f32.
func Pt(p image.Point) f32.Point { return f32.Pt(float32(p.X), float32(p.Y)) }

// Arc strokes a circular arc of radius r about centre c, starting at
// angle start (radians, 0 is the reading-independent east, clockwise on
// screen) and sweeping sweep radians, width pixels wide with round caps.
func Arc(gtx layout.Context, c f32.Point, r, start, sweep, width float32, col color.NRGBA) {
	if sweep == 0 || r <= 0 {
		return
	}
	from := f32.Pt(c.X+r*cos32(start), c.Y+r*sin32(start))
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(from)
	rel := c.Sub(from)
	p.Arc(rel, rel, sweep)
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: p.End(), Width: width}.Op())
	end := start + sweep
	Dot(gtx, from, width/2, col)
	Dot(gtx, f32.Pt(c.X+r*cos32(end), c.Y+r*sin32(end)), width/2, col)
}

// Ring strokes a whole circle of radius r about c.
func Ring(gtx layout.Context, c f32.Point, r, width float32, col color.NRGBA) {
	if r <= 0 {
		return
	}
	rect := image.Rect(int(c.X-r+.5), int(c.Y-r+.5), int(c.X+r+.5), int(c.Y+r+.5))
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: clip.Ellipse(rect).Path(gtx.Ops), Width: width}.Op())
}

func cos32(a float32) float32 { return float32(math.Cos(float64(a))) }
func sin32(a float32) float32 { return float32(math.Sin(float64(a))) }
