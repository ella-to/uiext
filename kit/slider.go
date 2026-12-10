package kit

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"

	"ella.to/uiext/draw"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

// SliderStyle is a horizontal slider over a widget.Float (0 to 1): a
// track filled to the value, and a knob. Map the value to your own range.
type SliderStyle struct {
	Track, Fill, Knob color.NRGBA
	TrackHeight       unit.Dp
	KnobSize          unit.Dp
	Disabled          bool

	th *theme.Theme
	f  *widget.Float
}

// Slider makes a slider for f.
func Slider(th *theme.Theme, f *widget.Float) SliderStyle {
	return SliderStyle{
		Track: th.Palette.Field, Fill: th.Palette.Accent, Knob: color.NRGBA{255, 255, 255, 255},
		TrackHeight: 6, KnobSize: 26, th: th, f: f,
	}
}

// Layout draws the slider across the available width and handles drags.
func (s SliderStyle) Layout(gtx C) D {
	if s.Disabled {
		gtx = gtx.Disabled()
	}
	k := gtx.Dp(s.KnobSize)
	w := gtx.Constraints.Max.X
	size := image.Pt(w, max(k, gtx.Dp(s.th.Feel.FingerSize)))
	gtx.Constraints = layout.Exact(size)
	// The value runs over the track between the knob's centres; the
	// Float's own input area is the whole slider, inset by half a knob.
	d := layoutx.Inset{Start: unit.Dp(float32(k) / 2 / gtx.Metric.PxPerDp), End: unit.Dp(float32(k) / 2 / gtx.Metric.PxPerDp)}.Layout(gtx, func(gtx C) D {
		inner := gtx.Constraints.Max.X
		dd := s.f.Layout(gtx, layout.Horizontal, s.KnobSize/2)
		v := max(0, min(1, s.f.Value))
		th := gtx.Dp(s.TrackHeight)
		y := (size.Y - th) / 2
		draw.Fill(gtx, image.Rect(0, y, inner, y+th), th/2, s.Track)
		fx := int(float32(inner) * v)
		x0, x1 := 0, fx
		if rtlCtx(gtx) {
			x0, x1 = inner-fx, inner
		}
		fill := s.Fill
		if s.Disabled {
			fill = s.th.Palette.Faint
		}
		draw.Fill(gtx, image.Rect(x0, y, x1, y+th), th/2, fill)
		kx := fx - k/2
		if rtlCtx(gtx) {
			kx = inner - fx - k/2
		}
		ky := (size.Y - k) / 2
		knob := image.Rect(kx, ky, kx+k, ky+k)
		draw.Fill(gtx, knob.Add(image.Pt(0, gtx.Dp(1))), k/2, color.NRGBA{A: 40})
		draw.Fill(gtx, knob, k/2, s.Knob)
		return dd
	})
	d.Size = size
	return d
}
