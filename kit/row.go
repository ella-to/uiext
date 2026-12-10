package kit

import (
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

// ListRowStyle is a full-width row of a list: something at the start (an
// icon, an avatar), a title with an optional subtitle, and something at
// the end (a time, a count, a chevron). With a Clickable it is one tap
// target that lights up when hovered or pressed.
type ListRowStyle struct {
	Title, Subtitle string
	// TitleWidget and SubtitleWidget replace the text lines.
	TitleWidget, SubtitleWidget layout.Widget
	Leading, Trailing           layout.Widget
	// Meta is a small line at the end of the title (a time).
	Meta string
	// Chevron shows a chevron at the end, for rows that open something.
	Chevron bool
	// Selected highlights the row (the open item beside a list).
	Selected bool
	Inset    layoutx.Inset
	Gap      unit.Dp // between the leading widget and the text
	// MaxLines limits the subtitle; zero is one line.
	MaxLines int

	TitleStyle, SubtitleStyle theme.TextStyle
	TitleColor, SubtitleColor color.NRGBA
	Hover, SelectedColor      color.NRGBA
	Radius                    unit.Dp

	th    *theme.Theme
	click *widget.Clickable
}

// ListRow makes a row. click may be nil for a row that does nothing.
// title and subtitle are content, not translated: translate interface
// text with th.T.
func ListRow(th *theme.Theme, click *widget.Clickable, title, subtitle string) ListRowStyle {
	ts := th.Type.Headline
	ts.Size = th.Type.Label.Size
	return ListRowStyle{
		Title: title, Subtitle: subtitle, Inset: layoutx.Inset{Top: 12, Bottom: 12, Start: 16, End: 14}, Gap: 14,
		TitleStyle: ts, SubtitleStyle: th.Type.Caption,
		TitleColor: th.Palette.Text, SubtitleColor: th.Palette.Muted,
		Hover: th.Palette.Hover, SelectedColor: th.Palette.AccentSoft,
		th: th, click: click,
	}
}

// NavRow makes a row that opens something: an icon in color, a title, a
// hint and a chevron. title and hint are translated.
func NavRow(th *theme.Theme, click *widget.Clickable, ic icon.Icon, c color.NRGBA, title, hint string) ListRowStyle {
	r := ListRow(th, click, th.T(title), th.T(hint))
	if ic != nil {
		r.Leading = icon.Widget(ic, 22, c)
	}
	r.Chevron = true
	return r
}

// Layout draws the row.
func (r ListRowStyle) Layout(gtx C) D {
	if r.click == nil {
		return r.content(gtx, 0)
	}
	p := animation.Pressed(gtx, r.click)
	return animation.Squeeze(gtx, p*b2f(r.th.Feel.Press == theme.PressSqueeze), animation.DepthRow, func(gtx C) D {
		return r.click.Layout(gtx, func(gtx C) D { return r.content(gtx, p) })
	})
}

func (r ListRowStyle) content(gtx C, p float32) D {
	th := r.th
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return draw.Behind(gtx, func(gtx C) D {
		return r.Inset.Layout(gtx, func(gtx C) D {
			return layoutx.Row{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(layoutx.If(r.Leading != nil, func(gtx C) D {
					return layoutx.Inset{End: r.Gap}.Layout(gtx, r.Leading)
				})),
				layout.Flexed(1, func(gtx C) D { return r.text(gtx) }),
				layout.Rigid(layoutx.If(r.Trailing != nil, func(gtx C) D {
					return layoutx.Inset{Start: 10}.Layout(gtx, r.Trailing)
				})),
				layout.Rigid(layoutx.If(r.Chevron, func(gtx C) D {
					return layoutx.Inset{Start: 8}.Layout(gtx, icon.Widget(icon.Forward, 18, th.Palette.Faint))
				})),
			)
		})
	}, func(gtx C, sz imagePoint) {
		rad := gtx.Dp(r.Radius)
		switch {
		case r.Selected:
			draw.Fill(gtx, draw.Rect(sz), rad, r.SelectedColor)
		case p > 0:
			draw.Fill(gtx, draw.Rect(sz), rad, r.Hover)
		case r.click != nil && r.click.Hovered():
			draw.Fill(gtx, draw.Rect(sz), rad, draw.Fade(r.Hover, .6))
		}
	})
}

func (r ListRowStyle) text(gtx C) D {
	th := r.th
	title := r.TitleWidget
	if title == nil {
		title = func(gtx C) D {
			return layoutx.Row{Alignment: layout.Baseline}.Layout(gtx,
				layout.Flexed(1, th.Text(r.TitleStyle, EmojiSpaces(r.Title)).In(r.TitleColor).One().Layout),
				layout.Rigid(layoutx.If(r.Meta != "", func(gtx C) D {
					return layoutx.Inset{Start: 8}.Layout(gtx, th.Text(th.Type.Caption, r.Meta).In(th.Palette.Faint).One().Layout)
				})),
			)
		}
	}
	sub := r.SubtitleWidget
	if sub == nil && r.Subtitle != "" {
		lines := r.MaxLines
		if lines == 0 {
			lines = 1
		}
		sub = th.Text(r.SubtitleStyle, EmojiSpaces(r.Subtitle)).In(r.SubtitleColor).Lines(lines).Layout
	}
	return layoutx.Stretch(gtx, title, layoutx.If(sub != nil, func(gtx C) D {
		return layoutx.Inset{Top: 3}.Layout(gtx, sub)
	}))
}
