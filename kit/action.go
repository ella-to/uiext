package kit

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"

	"ella.to/uiext/animation"
	"ella.to/uiext/draw"
	"ella.to/uiext/icon"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

// ActionTileStyle is a square-ish card with an icon over a label: the
// row of actions on a detail screen (Copy, Move, Share, Delete). Lay
// several out with layoutx.Grid.
type ActionTileStyle struct {
	Label    string
	Icon     icon.Icon
	Danger   bool
	Disabled bool
	Height   unit.Dp

	Background, Foreground color.NRGBA
	Radius                 unit.Dp
	Shadow                 draw.Shadow
	Press                  theme.Press

	th    *theme.Theme
	click *widget.Clickable
}

// ActionTile makes an action tile. label is translated.
func ActionTile(th *theme.Theme, click *widget.Clickable, ic icon.Icon, label string) ActionTileStyle {
	a := ActionTileStyle{
		Label: th.T(label), Icon: ic, Height: 84, Background: th.Palette.Card, Foreground: th.Palette.Text,
		Radius: th.Shape.Large, Press: th.Feel.Press, th: th, click: click,
	}
	if th.Feel.CardShadow {
		a.Shadow = draw.SoftShadow(th.Palette.Shadow)
	}
	return a
}

// Layout draws the tile across the available width.
func (a ActionTileStyle) Layout(gtx C) D {
	th := a.th
	if a.Disabled {
		gtx = gtx.Disabled()
	}
	fg := a.Foreground
	if a.Danger {
		fg = th.Palette.Danger.Fg
	}
	p := float32(0)
	if !a.Disabled {
		p = animation.Pressed(gtx, a.click)
	}
	return squeezeIf(gtx, a.Press, p, animation.DepthButton, func(gtx C) D {
		return a.click.Layout(gtx, func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return draw.Behind(gtx, func(gtx C) D {
				gtx.Constraints.Min.Y = gtx.Dp(a.Height)
				return layout.Center.Layout(gtx, func(gtx C) D {
					t := th.Text(th.Type.Caption.WithWeight(600), a.Label).In(fg).One().Center()
					if a.Disabled {
						t = t.In(th.Palette.Faint)
						fg = th.Palette.Faint
					}
					return layoutx.Inset{Start: 6, End: 6}.Layout(gtx, func(gtx C) D {
						return layoutx.Centered(gtx, icon.Widget(a.Icon, 22, fg), layoutx.VGap(6), t.Layout)
					})
				})
			}, func(gtx C, sz image.Point) {
				r := gtx.Dp(a.Radius)
				a.Shadow.Layout(gtx, sz, r)
				bg := a.Background
				if p > 0 {
					bg = draw.Mix(bg, th.Palette.Text, .1*p)
				}
				draw.Fill(gtx, draw.Rect(sz), r, bg)
				if th.Feel.CardBorder {
					draw.Stroke(gtx, draw.Rect(sz), r, 1, th.Palette.Border)
				}
			})
		})
	})
}

// QuoteStyle is a quoted message above a reply: who wrote it and its first
// line, beside a bar at the reading start.
type QuoteStyle struct {
	Author, Text string
	Bar, Name    color.NRGBA
	Body         color.NRGBA

	th *theme.Theme
}

// Quote makes a quote; author and text are content, not translated.
func Quote(th *theme.Theme, author, text string) QuoteStyle {
	return QuoteStyle{Author: author, Text: firstLine(text), Bar: th.Palette.Accent, Name: th.Palette.Accent, Body: th.Palette.Muted, th: th}
}

// OnFill returns q coloured for a filled bubble whose text is fg.
func (q QuoteStyle) OnFill(fg color.NRGBA) QuoteStyle {
	q.Bar, q.Name, q.Body = draw.Fade(fg, .8), fg, draw.Fade(fg, .8)
	return q
}

// Layout draws the quote.
func (q QuoteStyle) Layout(gtx C) D {
	th := q.th
	call, d := draw.Record(gtx, func(gtx C) D {
		return layoutx.Inset{Top: 2, Bottom: 2, Start: 10}.Layout(gtx, func(gtx C) D {
			return layoutx.Column(gtx,
				th.Text(th.Type.Caption.WithWeight(600), q.Author).In(q.Name).One().Own().Layout,
				th.Text(th.Type.Caption, q.Text).In(q.Body).One().Own().Layout,
			)
		})
	})
	w := gtx.Dp(3)
	x := layoutx.Mirror(gtx, 0, w, d.Size.X)
	draw.Fill(gtx, image.Rect(x, 0, x+w, d.Size.Y), w/2, q.Bar)
	call.Add(gtx.Ops)
	return d
}

func firstLine(s string) string {
	for i, r := range s {
		if r == '\n' {
			return s[:i]
		}
	}
	return s
}
