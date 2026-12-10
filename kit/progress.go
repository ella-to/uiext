package kit

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/unit"

	"ella.to/uiext/animation"
	"ella.to/uiext/draw"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

// SpinnerStyle is an activity indicator: an arc turning on a faint track.
type SpinnerStyle struct {
	Size  unit.Dp
	Width unit.Dp
	Color color.NRGBA
	Track color.NRGBA
}

// Spinner makes a spinner in the accent colour.
func Spinner(th *theme.Theme) SpinnerStyle {
	return SpinnerStyle{Size: 28, Width: 3, Color: th.Palette.Accent, Track: draw.Fade(th.Palette.Accent, .15)}
}

// Layout draws the spinner and asks for the next frame.
func (s SpinnerStyle) Layout(gtx C) D {
	px := gtx.Dp(s.Size)
	w := float32(gtx.Dp(s.Width))
	c := f32.Pt(float32(px)/2, float32(px)/2)
	r := float32(px)/2 - w/2
	draw.Ring(gtx, c, r, w, s.Track)
	t := float32(gtx.Now.UnixMilli()%1200) / 1200
	if animation.Reduced() {
		t = 0
	}
	// The arc turns and breathes: a quarter to three quarters of a turn.
	sweep := float32(math.Pi) * (0.5 + 0.5*float32(math.Sin(float64(t)*2*math.Pi)))
	draw.Arc(gtx, c, r, t*2*math.Pi-math.Pi/2, sweep+0.6, w, s.Color)
	animation.Invalidate(gtx)
	return D{Size: image.Pt(px, px)}
}

// MeterStyle is a bar of how much of something is used or done.
type MeterStyle struct {
	Value  float32 // 0 to 1
	Height unit.Dp
	Color  color.NRGBA
	Track  color.NRGBA
	// Animate glides the bar to a new value.
	Animate bool

	th *theme.Theme
}

// Meter makes a meter of value (0 to 1) in the accent colour.
func Meter(th *theme.Theme, value float32) MeterStyle {
	return MeterStyle{Value: value, Height: 7, Color: th.Palette.Accent, Track: th.Palette.Field, th: th}
}

// Layout draws the meter across the available width. Animated meters
// keep their motion in the theme by key (any comparable value: the
// meter's own state, an id).
func (m MeterStyle) Layout(gtx C) D {
	return m.draw(gtx, max(0, min(1, m.Value)))
}

// LayoutKey draws the meter, gliding to its value; key identifies it.
func (m MeterStyle) LayoutKey(gtx C, key any) D {
	v := m.th.Anim.Value(key).Animate(gtx, max(0, min(1, m.Value)), animation.Fade)
	return m.draw(gtx, v)
}

func (m MeterStyle) draw(gtx C, v float32) D {
	w := gtx.Constraints.Max.X
	h := gtx.Dp(m.Height)
	draw.Fill(gtx, image.Rect(0, 0, w, h), h/2, m.Track)
	if fw := int(float32(w) * v); fw > 0 {
		fw = max(fw, h)
		x := layoutx.Mirror(gtx, 0, fw, w)
		draw.Fill(gtx, image.Rect(x, 0, x+fw, h), h/2, m.Color)
	}
	return D{Size: image.Pt(w, h)}
}

// RingStyle is a circular progress: an arc of how much is left or done,
// with an optional label in the middle.
type RingStyle struct {
	Value float32 // 0 to 1
	Size  unit.Dp
	// Width is the stroke width; zero is a tenth of Size.
	Width unit.Dp
	Color color.NRGBA
	Track color.NRGBA
	Label string

	th *theme.Theme
}

// Ring makes a ring of value (0 to 1).
func Ring(th *theme.Theme, value float32) RingStyle {
	return RingStyle{Value: value, Size: 46, Color: th.Palette.Accent, Track: th.Palette.Field, th: th}
}

// Countdown makes a ring of a code's seconds left of its period, as
// authenticator apps show: green, then amber in the last ten seconds, red
// in the last five, with the seconds in the middle.
func Countdown(th *theme.Theme, left float64, period int) RingStyle {
	if period <= 0 {
		period = 30
	}
	c := th.Palette.Success.Fg
	switch {
	case left <= 5:
		c = th.Palette.Danger.Fg
	case left <= 10:
		c = th.Palette.Warning.Fg
	}
	r := Ring(th, float32(left/float64(period)))
	r.Color = c
	r.Label = th.Language.Digits(strconv.Itoa(int(math.Ceil(left))))
	return r
}

// Layout draws the ring.
func (r RingStyle) Layout(gtx C) D {
	px := gtx.Dp(r.Size)
	w := float32(gtx.Dp(r.Width))
	if w == 0 {
		w = float32(px) / 10
	}
	c := f32.Pt(float32(px)/2, float32(px)/2)
	rad := float32(px)/2 - w/2 - 1
	draw.Ring(gtx, c, rad, w, r.Track)
	if v := max(0, min(1, r.Value)); v > 0.002 {
		draw.Arc(gtx, c, rad, -math.Pi/2, 2*math.Pi*v, w, r.Color)
	}
	if r.Label != "" {
		gtx.Constraints = layout.Exact(image.Pt(px, px))
		ts := theme.TextStyle{Size: unit.Sp(float32(r.Size) * 0.33), Weight: font.Bold, Family: theme.Mono}
		layout.Center.Layout(gtx, r.th.Text(ts, r.Label).In(r.Color).Layout)
	}
	return D{Size: image.Pt(px, px)}
}

// LevelBarsStyle draws recent levels (a microphone's, a signal's) as
// rounded bars, newest at the reading end.
type LevelBarsStyle struct {
	Levels []float32 // 0 to 1, oldest first
	Height unit.Dp
	Bar    unit.Dp // bar width
	Gap    unit.Dp
	Color  color.NRGBA
}

// LevelBars makes level bars in the accent colour.
func LevelBars(th *theme.Theme, levels []float32) LevelBarsStyle {
	return LevelBarsStyle{Levels: levels, Height: 28, Bar: 3, Gap: 2, Color: draw.Fade(th.Palette.Accent, .86)}
}

// Layout draws the bars across the available width.
func (l LevelBarsStyle) Layout(gtx C) D {
	h := gtx.Dp(l.Height)
	w, sp := gtx.Dp(l.Bar), gtx.Dp(l.Gap)
	size := image.Pt(gtx.Constraints.Max.X, h)
	n := min(len(l.Levels), (size.X+sp)/(w+sp))
	x := size.X - w
	for i := len(l.Levels) - 1; i >= len(l.Levels)-n; i-- {
		bh := max(gtx.Dp(3), int(float32(h)*max(0, min(1, l.Levels[i]))))
		y := (h - bh) / 2
		px := layoutx.Mirror(gtx, x, w, size.X)
		draw.Fill(gtx, image.Rect(px, y, px+w, y+bh), w/2, l.Color)
		x -= w + sp
	}
	return D{Size: size}
}
