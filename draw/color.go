// Package draw holds the painting primitives the rest of uiext is built
// on: colour helpers, filled and stroked rounded rectangles, gradients,
// soft shadows (Gio draws no blur, so shadows are stacked translucent
// layers), scrims and hairlines, and op recording helpers.
//
// Everything here is stateless and draws at the origin of the current
// transform; position things with op.Offset or a layout.
package draw

import (
	"image/color"
	"math"
	"strconv"
	"strings"

	"gioui.org/layout"
	"gioui.org/op/paint"
)

// RGB makes an opaque colour from 0xRRGGBB.
func RGB(v uint32) color.NRGBA {
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
}

// ARGB makes a colour from 0xAARRGGBB.
func ARGB(v uint32) color.NRGBA {
	return color.NRGBA{A: uint8(v >> 24), R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v)}
}

// Hex parses "#rgb", "#rrggbb" or "#rrggbbaa" (the # is optional). It
// returns false when s is not a colour.
func Hex(s string) (color.NRGBA, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) == 6 {
		s += "ff"
	}
	if len(s) != 8 {
		return color.NRGBA{}, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return color.NRGBA{}, false
	}
	return color.NRGBA{R: uint8(v >> 24), G: uint8(v >> 16), B: uint8(v >> 8), A: uint8(v)}, true
}

// Alpha returns c with its alpha set to a.
func Alpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}

// Fade scales c's alpha by f (0 to 1).
func Fade(c color.NRGBA, f float32) color.NRGBA {
	c.A = uint8(float32(c.A)*clamp01(f) + .5)
	return c
}

// Mix blends from a to b by t (0: a, 1: b), alpha included.
func Mix(a, b color.NRGBA, t float32) color.NRGBA {
	t = clamp01(t)
	m := func(x, y uint8) uint8 { return uint8(float32(x) + (float32(y)-float32(x))*t + .5) }
	return color.NRGBA{R: m(a.R, b.R), G: m(a.G, b.G), B: m(a.B, b.B), A: m(a.A, b.A)}
}

// Lighten moves c toward white by t; Darken toward black.
func Lighten(c color.NRGBA, t float32) color.NRGBA {
	return Mix(c, color.NRGBA{R: 255, G: 255, B: 255, A: c.A}, t)
}

// Darken moves c toward black by t, keeping its alpha.
func Darken(c color.NRGBA, t float32) color.NRGBA {
	return Mix(c, color.NRGBA{A: c.A}, t)
}

// Luminance is c's relative luminance (WCAG), 0 (black) to 1 (white).
func Luminance(c color.NRGBA) float32 {
	lin := func(v uint8) float32 {
		f := float32(v) / 255
		if f <= 0.03928 {
			return f / 12.92
		}
		return float32(math.Pow(float64((f+0.055)/1.055), 2.4))
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// IsDark reports whether light text reads better than dark text on c
// (the luminance where contrast with black and with white is equal).
func IsDark(c color.NRGBA) bool { return Luminance(c) < 0.179 }

// OnColor picks dark or light, whichever reads better on bg.
func OnColor(bg, dark, light color.NRGBA) color.NRGBA {
	if IsDark(bg) {
		return light
	}
	return dark
}

func clamp01(v float32) float32 { return max(0, min(1, v)) }

// OpacityStack is an opacity pushed by Opacity; Pop it.
type OpacityStack struct {
	s  paint.OpacityStack
	on bool
}

// Opacity draws what follows at opacity o (0 to 1) until Pop, as
// paint.PushOpacity does, but adds nothing when o is 1. Gio draws an
// opacity layer into a texture of its own and blends it back, even fully
// opaque: over a screen or a sheet at rest that is a second drawing of it
// every frame.
func Opacity(gtx layout.Context, o float32) OpacityStack {
	if o >= 1 {
		return OpacityStack{}
	}
	return OpacityStack{s: paint.PushOpacity(gtx.Ops, max(0, o)), on: true}
}

// Pop ends the opacity.
func (s OpacityStack) Pop() {
	if s.on {
		s.s.Pop()
	}
}
