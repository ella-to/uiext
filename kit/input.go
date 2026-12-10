package kit

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"ella.to/uiext/draw"
	"ella.to/uiext/gesturex"
	"ella.to/uiext/i18n"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

// InputStyle is a text field's box: the editor on a rounded background
// whose outline lights up with focus. A tap anywhere in the box focuses
// the editor and raises the soft keyboard.
type InputStyle struct {
	Hint string
	// Mono sets the text in the theme's monospace (codes, keys).
	Mono bool
	// Leading and Trailing sit inside the box, before and after the text
	// (a search icon, a clear or reveal button).
	Leading, Trailing layout.Widget
	// MinHeight is the box's least height (taller for text areas); zero
	// is the theme's control height.
	MinHeight unit.Dp
	// Error outlines the box in the danger colour.
	Error bool
	// OwnDirection lays the text out in its own direction (a message in
	// another script than the interface's).
	OwnDirection bool
	// Pill rounds the ends fully (a chat composer, a search bar).
	Pill bool

	Background, BorderColor, FocusColor color.NRGBA
	TextColor, HintColor, Selection     color.NRGBA
	TextStyle                           theme.TextStyle
	Radius                              unit.Dp
	Inset                               layoutx.Inset

	th     *theme.Theme
	editor *widget.Editor
}

// Input makes a text field box. hint is translated.
func Input(th *theme.Theme, ed *widget.Editor, hint string) InputStyle {
	p := &th.Palette
	ts := th.Type.Body
	ts.Size = ts.Size * 1.04
	return InputStyle{
		Hint: th.T(hint), th: th, editor: ed,
		Background: p.Field, BorderColor: p.Border, FocusColor: p.Accent,
		TextColor: p.Text, HintColor: p.Faint, Selection: p.Selection,
		TextStyle: ts, Radius: th.Shape.Medium,
		Inset: layoutx.Symmetric(13, 14),
	}
}

// Layout draws the field.
func (s InputStyle) Layout(gtx C) D {
	th := s.th
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	focused := gtx.Focused(s.editor)
	call, d := draw.Record(gtx, func(gtx C) D {
		return s.Inset.Layout(gtx, func(gtx C) D {
			kids := make([]layout.FlexChild, 0, 5)
			if s.Leading != nil {
				kids = append(kids, layout.Rigid(s.Leading), layout.Rigid(layoutx.HGap(10)))
			}
			kids = append(kids, layout.Flexed(1, func(gtx C) D {
				e := material.Editor(th.Material(), s.editor, s.Hint)
				ts := s.TextStyle
				if s.Mono {
					ts.Family = theme.Mono
					ts.Size *= 0.92
				}
				e.Font = th.Font(ts)
				e.TextSize = ts.Size
				e.LineHeightScale = ts.LineHeight
				e.Color, e.HintColor, e.SelectionColor = s.TextColor, s.HintColor, s.Selection
				if s.OwnDirection {
					gtx = i18n.OwnDirection(gtx, s.editor.Text())
				}
				return e.Layout(gtx)
			}))
			if s.Trailing != nil {
				kids = append(kids, layout.Rigid(layoutx.HGap(8)), layout.Rigid(s.Trailing))
			}
			return layoutx.Row{Alignment: layout.Middle}.Layout(gtx, kids...)
		})
	})
	// Centre the content in a box taller than it.
	minH := gtx.Dp(dpOr(s.MinHeight, th.Feel.ControlHeight))
	dy := 0
	if s.MinHeight == 0 && d.Size.Y < minH {
		dy = (minH - d.Size.Y) / 2
	}
	d.Size.Y = max(d.Size.Y, minH)
	r := gtx.Dp(s.Radius)
	if s.Pill {
		r = d.Size.Y / 2
	}
	rect := draw.Rect(d.Size)
	draw.Fill(gtx, rect, r, s.Background)
	bc, bw := s.BorderColor, float32(gtx.Dp(th.Shape.Border))
	switch {
	case s.Error:
		bc, bw = th.Palette.Danger.Fg, float32(gtx.Dp(th.Shape.Focus))
	case focused:
		bc, bw = s.FocusColor, float32(gtx.Dp(th.Shape.Focus))
	}
	draw.Stroke(gtx, rect, r, bw, bc)
	gesturex.FocusArea(gtx, s.editor, d.Size)
	st := op.Offset(image.Pt(0, dy)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	st.Pop()
	return d
}

// FieldStyle is a labelled text field: a label above the box, and a hint
// or an error below it.
type FieldStyle struct {
	Label string
	Input InputStyle
	// Help is shown under the box; Error replaces it (and marks the box).
	Help, Error string

	LabelStyle theme.TextStyle
	LabelColor color.NRGBA

	th *theme.Theme
}

// Field makes a labelled field. label and hint are translated.
func Field(th *theme.Theme, ed *widget.Editor, label, hint string) FieldStyle {
	ls := th.Type.Caption
	ls.Weight = font.SemiBold
	return FieldStyle{
		Label: th.T(label), Input: Input(th, ed, hint),
		LabelStyle: ls, LabelColor: th.Palette.TextSecondary, th: th,
	}
}

// Layout draws the field.
func (f FieldStyle) Layout(gtx C) D {
	th := f.th
	in := f.Input
	in.Error = in.Error || f.Error != ""
	return layoutx.Stretch(gtx,
		layoutx.If(f.Label != "", func(gtx C) D {
			return layoutx.Inset{Bottom: 7, Start: 2}.Layout(gtx, th.Text(f.LabelStyle, f.Label).In(f.LabelColor).Layout)
		}),
		in.Layout,
		layoutx.If(f.Error != "" || f.Help != "", func(gtx C) D {
			msg, c := f.Help, th.Palette.Muted
			if f.Error != "" {
				msg, c = f.Error, th.Palette.Danger.Fg
			}
			return layoutx.Inset{Top: 6, Start: 2}.Layout(gtx, th.Text(th.Type.Caption, msg).In(c).Layout)
		}),
	)
}

// TextArea makes a multi-line field box at least lines lines tall.
func TextArea(th *theme.Theme, ed *widget.Editor, hint string, lines int) InputStyle {
	s := Input(th, ed, hint)
	ed.SingleLine = false
	lh := float32(s.TextStyle.Size) * 1.35
	s.MinHeight = unit.Dp(lh*float32(max(lines, 1))) + 26
	return s
}
