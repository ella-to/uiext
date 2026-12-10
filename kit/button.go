package kit

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"ella.to/uiext/animation"
	"ella.to/uiext/draw"
	"ella.to/uiext/icon"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

// Size is a control's size.
type Size uint8

const (
	Regular Size = iota
	Small
	Large
)

// ButtonStyle is a button: a label, an optional icon, a fill by Kind, and
// press feedback by the theme's feel.
type ButtonStyle struct {
	Kind  Kind
	Label string
	Icon  icon.Icon
	// IconAfter puts the icon after the label ("Next →").
	IconAfter bool
	Size      Size
	// FullWidth makes the button as wide as it may be.
	FullWidth bool
	Disabled  bool
	// Loading shows a spinner instead of the icon, and disables.
	Loading bool

	// Colours and shape, from the Kind and the theme; change to taste.
	Background  color.NRGBA
	Gradient    draw.Gradient
	Foreground  color.NRGBA
	BorderColor color.NRGBA
	Radius      unit.Dp
	Height      unit.Dp
	Padding     unit.Dp // on either side of the content
	TextStyle   theme.TextStyle
	// Press is the press feedback; Shadow the shadow (ShadowOffset draws
	// the theme's offset block, as Paper's ink buttons).
	Press  theme.Press
	Shadow theme.ButtonShadow
	// ShadowColor is the offset block's or the soft shadow's colour.
	ShadowColor color.NRGBA

	th    *theme.Theme
	click *widget.Clickable
}

// Button makes a primary button. label is translated.
func Button(th *theme.Theme, click *widget.Clickable, label string) ButtonStyle {
	return KindButton(th, click, Primary, label)
}

// KindButton makes a button of kind k. label is translated.
func KindButton(th *theme.Theme, click *widget.Clickable, k Kind, label string) ButtonStyle {
	b := ButtonStyle{Label: th.T(label), th: th, click: click, Press: th.Feel.Press}
	b.SetKind(k)
	return b
}

// SetKind changes the kind and the colours that come with it.
func (b *ButtonStyle) SetKind(k Kind) {
	th := b.th
	c := colorsFor(th, k)
	b.Kind, b.Background, b.Gradient, b.Foreground, b.BorderColor = k, c.bg, c.grad, c.fg, c.border
	b.Radius = th.Shape.Medium
	b.Height = th.Feel.ControlHeight
	b.Padding = 20
	b.TextStyle = th.Type.Label
	b.Shadow = theme.ShadowNone
	switch {
	case k == Primary:
		b.Shadow = th.Feel.ButtonShadow
		b.ShadowColor = th.OffsetColor()
	case c.shadow:
		b.Shadow = theme.ShadowSoft
		b.ShadowColor = th.Palette.Shadow
	}
	if k == TextOnly {
		b.Padding = 8
	}
}

// Layout draws the button.
func (b ButtonStyle) Layout(gtx C) D {
	th := b.th
	disabled := b.Disabled || b.Loading
	if disabled {
		gtx = gtx.Disabled()
	}
	h, ts := b.Height, b.TextStyle
	switch b.Size {
	case Small:
		h, ts.Size = th.Feel.SmallControl, ts.Size*0.9
	case Large:
		h, ts.Size = h+6, ts.Size*1.05
	}
	p := float32(0)
	if !disabled {
		p = animation.Pressed(gtx, b.click)
	}
	offset := b.Shadow == theme.ShadowOffset && !disabled && (b.Background.A > 0 || !b.Gradient.IsZero())
	if offset && b.FullWidth {
		// Leave room for the block, which whatever holds the button
		// would clip.
		gtx.Constraints.Max.X -= gtx.Dp(3)
	}
	body := func(gtx C) D {
		return squeezeIf(gtx, b.Press, p, animation.DepthButton, func(gtx C) D {
			return b.click.Layout(gtx, func(gtx C) D { return b.draw(gtx, h, ts, p, disabled) })
		})
	}
	if offset {
		return offsetBlock(gtx, 3, gtx.Dp(b.Radius), b.ShadowColor, p, body)
	}
	return body(gtx)
}

func (b ButtonStyle) draw(gtx C, h unit.Dp, ts theme.TextStyle, p float32, disabled bool) D {
	th := b.th
	fg := b.Foreground
	if disabled {
		fg = th.Palette.Faint
	}
	if b.FullWidth {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
	}
	gtx.Constraints.Min.Y = gtx.Dp(h)
	call, d := draw.Record(gtx, func(gtx C) D {
		return layout.Center.Layout(gtx, func(gtx C) D {
			return layoutx.Inset{Start: b.Padding, End: b.Padding}.Layout(gtx, func(gtx C) D {
				return b.content(gtx, ts, fg)
			})
		})
	})
	r := gtx.Dp(b.Radius)
	rect := draw.Rect(d.Size)
	filled := b.Background.A > 0 || !b.Gradient.IsZero()
	switch {
	case disabled && filled:
		draw.Fill(gtx, rect, r, th.Palette.Field)
	case filled:
		if b.Shadow == theme.ShadowSoft {
			draw.SoftShadow(b.ShadowColor).Layout(gtx, d.Size, r)
		}
		bg := b.Background
		if b.Press == theme.PressSqueeze && p > 0 {
			bg = draw.Mix(bg, th.Palette.Text, .14*p)
		}
		draw.Paint(gtx, rect, draw.Uniform(r), bg, b.Gradient)
		if b.Press == theme.PressDim && p > 0 {
			draw.Fill(gtx, rect, r, color.NRGBA{A: uint8(40 * p)})
		}
	default:
		switch {
		case b.Press == theme.PressDim && p > 0:
			draw.Fill(gtx, rect, r, th.Palette.Hover)
		case p > 0:
			draw.Fill(gtx, rect, r, draw.Fade(orDefault(b.BorderColor, th.Palette.Hover), .3*p))
		case b.click.Hovered() && b.Kind != TextOnly:
			draw.Fill(gtx, rect, r, draw.Fade(th.Palette.Hover, .7))
		}
	}
	if b.BorderColor.A > 0 {
		draw.Stroke(gtx, rect, r, float32(gtx.Dp(1.5)), b.BorderColor)
	}
	call.Add(gtx.Ops)
	if gtx.Focused(b.click) {
		focusRing(gtx, th, d.Size, r)
	}
	return d
}

func (b ButtonStyle) content(gtx C, ts theme.TextStyle, fg color.NRGBA) D {
	th := b.th
	isz := unit.Dp(float32(ts.Size) * 1.25)
	var lead layout.Widget
	switch {
	case b.Loading:
		lead = func(gtx C) D {
			s := gtx.Dp(isz)
			gtx.Constraints = layout.Exact(image.Pt(s, s))
			l := material.Loader(th.Material())
			l.Color = fg
			return l.Layout(gtx)
		}
	case b.Icon != nil:
		lead = icon.Widget(b.Icon, isz, fg)
	}
	label := th.Text(ts, b.Label).In(fg).One()
	label.Alignment = text.Middle
	if ts.Weight == 0 {
		label.Style.Weight = font.SemiBold
	}
	var ws []layout.Widget
	if b.Label != "" {
		ws = append(ws, label.Layout)
	}
	if lead != nil {
		if b.IconAfter {
			ws = append(ws, lead)
		} else {
			ws = append([]layout.Widget{lead}, ws...)
		}
	}
	return layoutx.HStack(gtx, 8, ws...)
}

// IconButtonStyle is a square or round button showing an icon.
type IconButtonStyle struct {
	Kind     Kind
	Icon     icon.Icon
	Size     unit.Dp // the button's side
	IconSize unit.Dp // zero is half of Size
	// Round makes a circle; otherwise a rounded square.
	Round    bool
	Disabled bool
	// Description is for screen readers.
	Description string

	Background  color.NRGBA
	Gradient    draw.Gradient
	Foreground  color.NRGBA
	BorderColor color.NRGBA
	Press       theme.Press
	Shadow      theme.ButtonShadow
	ShadowColor color.NRGBA

	th    *theme.Theme
	click *widget.Clickable
}

// IconButton makes a plain round icon button (no fill until hovered), as
// in toolbars and headers.
func IconButton(th *theme.Theme, click *widget.Clickable, ic icon.Icon) IconButtonStyle {
	b := IconButtonStyle{Icon: ic, Size: 40, Round: true, th: th, click: click, Press: th.Feel.Press}
	b.SetKind(Plain)
	return b
}

// KindIconButton makes an icon button filled by kind k, a rounded square
// of the theme's control height (a floating action button is
// KindIconButton(th, &c, kit.Accent, icon.Plus)).
func KindIconButton(th *theme.Theme, click *widget.Clickable, k Kind, ic icon.Icon) IconButtonStyle {
	b := IconButtonStyle{Icon: ic, Size: th.Feel.ControlHeight, th: th, click: click, Press: th.Feel.Press}
	b.SetKind(k)
	return b
}

// SetKind changes the kind and the colours that come with it.
func (b *IconButtonStyle) SetKind(k Kind) {
	c := colorsFor(b.th, k)
	b.Kind, b.Background, b.Gradient, b.Foreground, b.BorderColor = k, c.bg, c.grad, c.fg, c.border
	b.Shadow = theme.ShadowNone
	if k == Primary {
		b.Shadow, b.ShadowColor = b.th.Feel.ButtonShadow, b.th.OffsetColor()
	}
	if k == Plain {
		b.Foreground = b.th.Palette.Text
	}
}

// Layout draws the button.
func (b IconButtonStyle) Layout(gtx C) D {
	th := b.th
	if b.Disabled {
		gtx = gtx.Disabled()
	}
	p := float32(0)
	if !b.Disabled {
		p = animation.Pressed(gtx, b.click)
	}
	px := gtx.Dp(b.Size)
	radius := px * 3 / 10
	if b.Round {
		radius = px / 2
	}
	filled := b.Background.A > 0 || !b.Gradient.IsZero()
	body := func(gtx C) D {
		return squeezeIf(gtx, b.Press, p, animation.DepthIcon, func(gtx C) D {
			return b.click.Layout(gtx, func(gtx C) D {
				sz := image.Pt(px, px)
				rect := draw.Rect(sz)
				switch {
				case filled:
					bg := b.Background
					if b.Disabled {
						bg = th.Palette.Field
					} else if p > 0 && b.Press != theme.PressDim {
						bg = draw.Mix(bg, th.Palette.Text, .14*p)
					}
					if b.Disabled {
						draw.Fill(gtx, rect, radius, bg)
					} else {
						draw.Paint(gtx, rect, draw.Uniform(radius), bg, b.Gradient)
					}
					if b.Press == theme.PressDim && p > 0 {
						draw.Fill(gtx, rect, radius, color.NRGBA{A: uint8(40 * p)})
					}
				case b.click.Hovered() || p > 0:
					draw.Fill(gtx, rect, radius, th.Palette.Hover)
				}
				if b.BorderColor.A > 0 {
					draw.Stroke(gtx, rect, radius, float32(gtx.Dp(1.5)), b.BorderColor)
				}
				fg := b.Foreground
				if b.Disabled {
					fg = th.Palette.Faint
				}
				isz := b.IconSize
				if isz == 0 {
					isz = b.Size / 2
				}
				gtx.Constraints = layout.Exact(sz)
				d := layout.Center.Layout(gtx, icon.Widget(b.Icon, isz, fg))
				if gtx.Focused(b.click) {
					focusRing(gtx, th, sz, radius)
				}
				return d
			})
		})
	}
	if b.Shadow == theme.ShadowOffset && filled && !b.Disabled {
		return offsetBlock(gtx, 3, radius, b.ShadowColor, p, body)
	}
	return body(gtx)
}

// LinkStyle is text that acts as a button.
type LinkStyle struct {
	Label     string
	Color     color.NRGBA
	TextStyle theme.TextStyle
	Underline bool

	th    *theme.Theme
	click *widget.Clickable
}

// Link makes a text button in the accent colour. label is translated.
func Link(th *theme.Theme, click *widget.Clickable, label string) LinkStyle {
	return LinkStyle{Label: th.T(label), Color: th.Palette.Accent, TextStyle: th.Type.Label, th: th, click: click}
}

// Layout draws the link.
func (l LinkStyle) Layout(gtx C) D {
	p := animation.Pressed(gtx, l.click)
	c := l.Color
	if p > 0 {
		c = draw.Fade(c, 1-.4*p)
	}
	return l.click.Layout(gtx, func(gtx C) D {
		return layoutx.Symmetric(10, 6).Layout(gtx, func(gtx C) D {
			call, d := draw.Record(gtx, l.th.Text(l.TextStyle, l.Label).In(c).One().Layout)
			call.Add(gtx.Ops)
			if l.Underline || l.click.Hovered() {
				y := d.Size.Y - gtx.Dp(1)
				draw.Fill(gtx, image.Rect(0, y, d.Size.X, y+max(1, gtx.Dp(1))), 0, c)
			}
			return d
		})
	})
}
