// Package kit is uiext's components: buttons, fields, switches, chips,
// segmented controls, cards, list rows, avatars, badges, meters, banners,
// chat bubbles and more.
//
// Every component follows Gio's material convention. A constructor takes
// the theme and the widget state and returns a style struct prefilled from
// the theme's look; change any exported field, then call Layout:
//
//	save := kit.Button(th, &s.save, "Save")
//	save.Icon = icon.Check
//	save.FullWidth = true
//	save.Layout(gtx)
//
//	if s.save.Clicked(gtx) { ... } // state is Gio's own: Clickable, Bool, Enum, Editor
//
// Text given to constructors is interface text and is translated through
// the theme's language; assign a field afterwards for text that must not
// be translated (a name, a message). Components lay out in the reading
// direction of gtx.Locale (see theme.Frame) and animate through
// th.Anim, keyed by their widget state.
package kit

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"ella.to/uiext/animation"
	"ella.to/uiext/draw"
	"ella.to/uiext/i18n"
	"ella.to/uiext/theme"
)

type (
	C = layout.Context
	D = layout.Dimensions
)

// Kind is the visual weight of a button-like control.
type Kind uint8

const (
	Primary       Kind = iota // the main action: Primary fill (or its gradient)
	Secondary                 // a soft fill: Field
	Outline                   // no fill, an outline
	Plain                     // no fill until hovered (icon buttons, toolbars)
	Danger                    // a soft danger fill
	DangerOutline             // a danger outline
	Accent                    // the Accent fill
	Success                   // the success colour fill
	Elevated                  // a card with a soft shadow
	TextOnly                  // a link: no fill, Accent text
)

// kindColors is how a kind fills, outlines and colours its content.
type kindColors struct {
	bg     color.NRGBA
	grad   draw.Gradient
	fg     color.NRGBA
	border color.NRGBA
	shadow bool // a soft shadow (Elevated)
}

func colorsFor(th *theme.Theme, k Kind) kindColors {
	p := &th.Palette
	switch k {
	case Secondary:
		return kindColors{bg: p.Field, fg: p.Text}
	case Outline:
		return kindColors{fg: p.Text, border: p.Border}
	case Plain:
		return kindColors{fg: p.Text}
	case Danger:
		return kindColors{bg: p.Danger.Bg, fg: p.Danger.Fg}
	case DangerOutline:
		return kindColors{fg: p.Danger.Fg, border: draw.Alpha(p.Danger.Fg, 0x99)}
	case Accent:
		return kindColors{bg: p.Accent, fg: p.OnAccent}
	case Success:
		return kindColors{bg: p.Success.Fg, fg: draw.OnColor(p.Success.Fg, p.Text, color.NRGBA{255, 255, 255, 255})}
	case Elevated:
		return kindColors{bg: p.Card, fg: p.Text, shadow: true}
	case TextOnly:
		return kindColors{fg: p.Accent}
	}
	return kindColors{bg: p.Primary, grad: p.PrimaryGradient, fg: p.OnPrimary}
}

// pressStyle draws a control's press feedback around its content, as the
// theme's feel says: a dark wash, a squeeze, or a sink into an offset
// shadow (which the control draws itself).
func squeezeIf(gtx C, press theme.Press, p, depth float32, w layout.Widget) D {
	if press == theme.PressSqueeze {
		return animation.Squeeze(gtx, p, depth, w)
	}
	return w(gtx)
}

// offsetBlock lays w out over a solid block of c offset down and toward
// the reading end by off: a printed, stamped look. Pressed (p from 0 to
// 1) w sinks onto the block. The block is drawn outside w's bounds.
func offsetBlock(gtx C, off unit.Dp, radius int, c color.NRGBA, p float32, w layout.Widget) D {
	m := op.Record(gtx.Ops)
	d := w(gtx)
	call := m.Stop()
	dir := 1
	if i18n.IsRTL(gtx) {
		dir = -1
	}
	o := int(float32(gtx.Dp(off)) * (1 - p))
	if o > 0 {
		st := op.Offset(image.Pt(dir*o, o)).Push(gtx.Ops)
		draw.Fill(gtx, draw.Rect(d.Size), radius, c)
		st.Pop()
	}
	sink := int(float32(gtx.Dp(off)) * p * 2 / 3)
	defer op.Offset(image.Pt(dir*sink, sink)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	return d
}

// focusRing outlines a focused control.
func focusRing(gtx C, th *theme.Theme, sz image.Point, radius int) {
	g := gtx.Dp(2)
	r := image.Rect(-g, -g, sz.X+g, sz.Y+g)
	draw.Stroke(gtx, r, radius+g, float32(gtx.Dp(2)), draw.Alpha(th.Palette.Accent, 0xb0))
}

func rtlCtx(gtx C) bool { return i18n.IsRTL(gtx) }

// orDefault returns c unless it is zero.
func orDefault(c, def color.NRGBA) color.NRGBA {
	if c == (color.NRGBA{}) {
		return def
	}
	return c
}

func dpOr(v, def unit.Dp) unit.Dp {
	if v == 0 {
		return def
	}
	return v
}
