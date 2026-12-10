package kit

import (
	"image"

	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/unit"

	"ella.to/uiext/draw"
	"ella.to/uiext/icon"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

type imagePoint = image.Point

// BannerStyle is a message on a soft tone: an error under a form, a
// notice above a list, a warning on a card.
type BannerStyle struct {
	Title, Text string
	Icon        icon.Icon
	Tone        theme.Tone
	// Action is an optional widget at the end (a button, a link).
	Action layout.Widget
	Radius unit.Dp
	Inset  layoutx.Inset

	th *theme.Theme
}

// Banner makes a banner in tone. text is translated.
func Banner(th *theme.Theme, tone theme.Tone, text string) BannerStyle {
	return BannerStyle{Text: th.T(text), Tone: tone, Radius: th.Shape.Medium, Inset: layoutx.Symmetric(12, 14), th: th}
}

// ErrorBanner makes a danger banner with an alert icon; empty text draws
// nothing.
func ErrorBanner(th *theme.Theme, text string) BannerStyle {
	b := Banner(th, th.Palette.Danger, text)
	b.Icon = icon.Alert
	return b
}

// Layout draws the banner across the available width; nothing when it
// has no text and no title.
func (b BannerStyle) Layout(gtx C) D {
	if b.Text == "" && b.Title == "" {
		return D{}
	}
	th := b.th
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return draw.Behind(gtx, func(gtx C) D {
		return b.Inset.Layout(gtx, func(gtx C) D {
			return layoutx.Row{Alignment: layout.Start}.Layout(gtx,
				layout.Rigid(layoutx.If(b.Icon != nil, func(gtx C) D {
					return layoutx.Inset{End: 10, Top: 1}.Layout(gtx, icon.Widget(b.Icon, 20, b.Tone.Fg))
				})),
				layout.Flexed(1, func(gtx C) D {
					ts := th.Type.Caption
					ts.Size = th.Type.Body.Size * .94
					return layoutx.Column(gtx,
						layoutx.If(b.Title != "", th.Text(th.Type.Headline, b.Title).In(b.Tone.Fg).Layout),
						layoutx.If(b.Text != "", th.Text(ts, b.Text).In(b.Tone.Fg).Layout),
					)
				}),
				layout.Rigid(layoutx.If(b.Action != nil, func(gtx C) D {
					return layoutx.Inset{Start: 10}.Layout(gtx, b.Action)
				})),
			)
		})
	}, func(gtx C, sz image.Point) {
		draw.Fill(gtx, draw.Rect(sz), gtx.Dp(b.Radius), b.Tone.Bg)
	})
}

// EmptyStyle is what a screen shows when it has nothing yet: art, a
// title, a line of explanation and an action.
type EmptyStyle struct {
	Art         layout.Widget
	Title, Body string
	Action      layout.Widget
	MaxWidth    unit.Dp

	th *theme.Theme
}

// Empty makes an empty state with ic on a soft accent tile. title and
// body are translated.
func Empty(th *theme.Theme, ic icon.Icon, title, body string) EmptyStyle {
	e := EmptyStyle{Title: th.T(title), Body: th.T(body), MaxWidth: 340, th: th}
	if ic != nil {
		t := Tile(th, ic, theme.Tone{Fg: th.Palette.Accent, Bg: th.Palette.AccentSoft})
		t.Size = 76
		t.IconScale = .48
		e.Art = t.Layout
	}
	return e
}

// Layout draws the empty state centred in the available space.
func (e EmptyStyle) Layout(gtx C) D {
	th := e.th
	return layout.Center.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(e.MaxWidth))
		gtx.Constraints.Min.X = 0
		return layoutx.Centered(gtx,
			layoutx.If(e.Art != nil, e.Art),
			layoutx.If(e.Art != nil, layoutx.VGap(18)),
			layoutx.If(e.Title != "", th.Text(th.Type.Title, e.Title).Center().Layout),
			layoutx.If(e.Body != "", func(gtx C) D {
				t := th.Text(th.Type.Caption, e.Body).In(th.Palette.Muted)
				t.Alignment = text.Middle
				return layoutx.Inset{Top: 8}.Layout(gtx, t.Layout)
			}),
			layoutx.If(e.Action != nil, func(gtx C) D {
				return layoutx.Inset{Top: 20}.Layout(gtx, e.Action)
			}),
		)
	})
}
