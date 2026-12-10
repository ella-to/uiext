package draw

import (
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

// Shadow is a soft shadow under a rounded rectangle, approximated by a
// few translucent layers that grow and drop (Gio has no blur). The zero
// Shadow draws nothing.
type Shadow struct {
	Color  color.NRGBA // the shadow's hue; its alpha is ignored
	Layers []uint8     // the alpha of each layer, innermost first
	Drop   unit.Dp     // how far each successive layer drops
	Spread unit.Dp     // how far each successive layer grows
}

// SoftShadow is a gentle card shadow (three layers dropping 1, 4, 7 dp).
func SoftShadow(c color.NRGBA) Shadow {
	return Shadow{Color: c, Layers: []uint8{10, 7, 5}, Drop: 3, Spread: 1}
}

// DeepShadow is a stronger shadow for floating panels and dialogs.
func DeepShadow(c color.NRGBA) Shadow {
	return Shadow{Color: c, Layers: []uint8{22, 14, 9, 5}, Drop: 4, Spread: 2}
}

// Layout draws the shadow under a rectangle of size sz at the origin with
// corner radius radius (pixels).
func (s Shadow) Layout(gtx layout.Context, sz image.Point, radius int) {
	if len(s.Layers) == 0 {
		return
	}
	for i, a := range s.Layers {
		off := gtx.Dp(1 + s.Drop*unit.Dp(i))
		grow := gtx.Dp(s.Spread * unit.Dp(i))
		r := image.Rect(-grow, off-grow, sz.X+grow, sz.Y+off+grow)
		c := s.Color
		c.A = a
		paint.FillShape(gtx.Ops, c, RRect(r, Uniform(radius+grow)).Op(gtx.Ops))
	}
}

// Glow paints a soft halo around a rectangle of size sz (a logo, a
// highlighted tile): rings of c, fading outward, dropped by drop.
func Glow(gtx layout.Context, sz image.Point, radius int, c color.NRGBA, rings int, drop unit.Dp) {
	for i := rings; i >= 1; i-- {
		g := gtx.Dp(unit.Dp(2 * i))
		d := gtx.Dp(drop)
		r := image.Rect(-g, -g+d, sz.X+g, sz.Y+g+d)
		paint.FillShape(gtx.Ops, c, RRect(r, Uniform(radius+g)).Op(gtx.Ops))
	}
}

// EdgeShadow is the soft shadow along an edge of a screen sliding over
// another: a gradient from transparent to c at strength (0 to 1). r is the
// area beside the edge: left of it when vertical is true (a screen sliding
// sideways), above it otherwise (a sheet rising).
func EdgeShadow(gtx layout.Context, r image.Rectangle, vertical bool, c color.NRGBA, strength float32) {
	if c == (color.NRGBA{}) {
		c = color.NRGBA{A: 70}
	}
	c = Fade(c, strength)
	if c.A == 0 {
		return
	}
	g := paint.LinearGradientOp{Color1: color.NRGBA{R: c.R, G: c.G, B: c.B}, Color2: c}
	if vertical {
		g.Stop1, g.Stop2 = f32.Pt(float32(r.Min.X), 0), f32.Pt(float32(r.Max.X), 0)
	} else {
		g.Stop1, g.Stop2 = f32.Pt(0, float32(r.Min.Y)), f32.Pt(0, float32(r.Max.Y))
	}
	defer clip.Rect(r).Push(gtx.Ops).Pop()
	g.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}
