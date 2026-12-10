package kit

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/unit"

	"ella.to/uiext/draw"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

// SurfaceStyle is a rounded panel behind content: a card, a group of
// rows, a banner.
type SurfaceStyle struct {
	Background color.NRGBA
	Gradient   draw.Gradient
	Radius     unit.Dp
	// Corners overrides Radius per corner when set (pixels are computed
	// from these dp values).
	Corners     *[4]unit.Dp // NW, NE, SE, SW
	BorderColor color.NRGBA
	BorderWidth unit.Dp
	Shadow      draw.Shadow
	Inset       layoutx.Inset
	// FullWidth makes the surface as wide as it may be.
	FullWidth bool
}

// Surface makes a plain panel of colour bg with the theme's large radius.
func Surface(th *theme.Theme, bg color.NRGBA) SurfaceStyle {
	return SurfaceStyle{Background: bg, Radius: th.Shape.Large}
}

// Card makes a card as the theme's feel draws them: the Card colour, the
// large radius, an outline and a soft shadow when the feel asks for them.
func Card(th *theme.Theme) SurfaceStyle {
	s := SurfaceStyle{Background: th.Palette.Card, Radius: th.Shape.Large, FullWidth: true}
	if th.Feel.CardBorder {
		s.BorderColor, s.BorderWidth = th.Palette.Border, th.Shape.Border
	}
	if th.Feel.CardShadow {
		s.Shadow = draw.SoftShadow(th.Palette.Shadow)
	}
	return s
}

// Padded returns s with content inset by v on every side.
func (s SurfaceStyle) Padded(v unit.Dp) SurfaceStyle { s.Inset = layoutx.UniformInset(v); return s }

// Layout draws w on the surface.
func (s SurfaceStyle) Layout(gtx C, w layout.Widget) D {
	if s.FullWidth {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
	}
	call, d := draw.Record(gtx, func(gtx C) D { return s.Inset.Layout(gtx, w) })
	rect := draw.Rect(d.Size)
	cs := draw.Uniform(gtx.Dp(s.Radius))
	if s.Corners != nil {
		c := s.Corners
		cs = draw.Corners{NW: gtx.Dp(c[0]), NE: gtx.Dp(c[1]), SE: gtx.Dp(c[2]), SW: gtx.Dp(c[3])}
	}
	s.Shadow.Layout(gtx, d.Size, cs.NW)
	draw.Paint(gtx, rect, cs, s.Background, s.Gradient)
	if s.BorderColor.A > 0 {
		draw.StrokeCorners(gtx, rect, cs, float32(gtx.Dp(dpOr(s.BorderWidth, 1))), s.BorderColor)
	}
	call.Add(gtx.Ops)
	return d
}

// DividerStyle is a hairline across the available width.
type DividerStyle struct {
	Color     color.NRGBA
	Thickness unit.Dp
	// Inset indents the line from the start (rows with icons) and end.
	Inset layoutx.Inset
}

// Divider makes a hairline in the border colour.
func Divider(th *theme.Theme) DividerStyle {
	return DividerStyle{Color: th.Palette.Border, Thickness: .75}
}

// Layout draws the line.
func (s DividerStyle) Layout(gtx C) D {
	return s.Inset.Layout(gtx, func(gtx C) D { return draw.HLine(gtx, s.Thickness, s.Color) })
}

// SectionStyle is the small heading above a group of rows or cards
// ("PROFILE", "Appearance").
type SectionStyle struct {
	Title     string
	Color     color.NRGBA
	TextStyle theme.TextStyle
	Inset     layoutx.Inset
	// Trailing is an optional widget at the end of the line (a "See all"
	// link, a count).
	Trailing layout.Widget

	th *theme.Theme
}

// Section makes a section heading. title is translated.
func Section(th *theme.Theme, title string) SectionStyle {
	ts := th.Type.Overline
	if th.Feel.SectionUpper {
		ts.Upper = true
	}
	return SectionStyle{
		Title: th.T(title), Color: th.Palette.Muted, TextStyle: ts,
		Inset: layoutx.Inset{Top: 22, Bottom: 8, Start: 4, End: 4},
		th:    th,
	}
}

// Layout draws the heading.
func (s SectionStyle) Layout(gtx C) D {
	return s.Inset.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layoutx.Row{Alignment: layout.Baseline}.Layout(gtx,
			layout.Flexed(1, s.th.Text(s.TextStyle, s.Title).In(s.Color).One().Layout),
			layout.Rigid(layoutx.If(s.Trailing != nil, s.Trailing)),
		)
	})
}

// GroupStyle is rows on one card with dividers between them: the grouped
// lists of settings screens.
type GroupStyle struct {
	Card    SurfaceStyle
	Divider DividerStyle
}

// Group makes a group on a card; dividers start past a row's icon.
func Group(th *theme.Theme) GroupStyle {
	d := Divider(th)
	d.Inset = layoutx.Inset{Start: 16}
	return GroupStyle{Card: Card(th), Divider: d}
}

// Layout draws rows on the card, clipped to its corners.
func (g GroupStyle) Layout(gtx C, rows ...layout.Widget) D {
	return g.Card.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		kids := make([]layout.FlexChild, 0, 2*len(rows))
		for i, r := range rows {
			if i > 0 {
				kids = append(kids, layout.Rigid(g.Divider.Layout))
			}
			kids = append(kids, layout.Rigid(r))
		}
		call, d := draw.Record(gtx, func(gtx C) D {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
		})
		r := gtx.Dp(g.Card.Radius)
		defer draw.RRect(image.Rectangle{Max: d.Size}, draw.Uniform(r)).Push(gtx.Ops).Pop()
		call.Add(gtx.Ops)
		return d
	})
}
