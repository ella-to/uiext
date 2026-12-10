package theme

import (
	"image/color"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	"ella.to/uiext/i18n"
)

// Family picks one of the theme's typefaces.
type Family uint8

const (
	Sans  Family = iota // the interface's typeface
	Serif               // display titles
	Mono                // codes, numbers, kickers
)

// TextStyle is how a role of text looks.
type TextStyle struct {
	Size   unit.Sp
	Weight font.Weight
	Family Family
	Italic bool
	// LineHeight is a multiple of Size; zero is the font's own.
	LineHeight float32
	// Upper draws the text in capitals (section kickers).
	Upper bool
}

// WithSize returns s at another size.
func (s TextStyle) WithSize(sz unit.Sp) TextStyle { s.Size = sz; return s }

// WithWeight returns s at another weight.
func (s TextStyle) WithWeight(w font.Weight) TextStyle { s.Weight = w; return s }

// Typography is a theme's typefaces and its text roles.
type Typography struct {
	// The typefaces of each Family, as registered with the shaper ("" is
	// the shaper's default).
	Sans, Serif, Mono font.Typeface

	Display  TextStyle // a screen's large title
	Title    TextStyle // a sheet's or a card's title
	Headline TextStyle // a bar's title, a row's title
	Body     TextStyle // running text
	Label    TextStyle // buttons and controls
	Caption  TextStyle // hints and secondary lines
	Overline TextStyle // the small heading above a group
	Code     TextStyle // codes, keys, numbers
}

// Font is the font.Font for s.
func (t *Typography) Font(s TextStyle) font.Font {
	f := font.Font{Weight: s.Weight}
	switch s.Family {
	case Serif:
		f.Typeface = t.Serif
	case Mono:
		f.Typeface = t.Mono
	default:
		f.Typeface = t.Sans
	}
	if s.Italic {
		f.Style = font.Italic
	}
	return f
}

// Text draws a run of text in a style. Make one with Theme.Text; change
// its fields; call Layout.
type Text struct {
	Style     TextStyle
	Color     color.NRGBA
	Alignment text.Alignment
	MaxLines  int
	// Truncator ends a cut text ("…" by default when MaxLines is set).
	Truncator string
	// WrapPolicy chooses where lines break.
	WrapPolicy text.WrapPolicy
	// OwnDirection lays the text out in its own direction, from its first
	// letter, rather than the interface's: for content (a message, a
	// name) that may be in another script than the interface.
	OwnDirection bool
	Text         string

	shaper *text.Shaper
	typo   *Typography
}

// Layout draws the text.
func (t Text) Layout(gtx layout.Context) layout.Dimensions {
	s := t.Text
	if t.Style.Upper {
		s = strings.ToUpper(s)
	}
	l := widget.Label{
		Alignment:       t.Alignment,
		MaxLines:        t.MaxLines,
		Truncator:       t.Truncator,
		WrapPolicy:      t.WrapPolicy,
		LineHeightScale: t.Style.LineHeight,
	}
	if t.MaxLines > 0 && l.Truncator == "" {
		l.Truncator = "…"
	}
	if t.OwnDirection {
		gtx = i18n.OwnDirection(gtx, s)
	}
	m := op.Record(gtx.Ops)
	paint.ColorOp{Color: t.Color}.Add(gtx.Ops)
	c := m.Stop()
	return l.Layout(gtx, t.shaper, t.typo.Font(t.Style), t.Style.Size, s, c)
}

// Own lays the text out in its own direction (see OwnDirection).
func (t Text) Own() Text { t.OwnDirection = true; return t }

// One limits the text to a single line ending in an ellipsis.
func (t Text) One() Text { t.MaxLines = 1; return t }

// Lines limits the text to n lines.
func (t Text) Lines(n int) Text { t.MaxLines = n; return t }

// Center centres the text.
func (t Text) Center() Text { t.Alignment = text.Middle; return t }

// End aligns the text to the reading end.
func (t Text) End() Text { t.Alignment = text.End; return t }

// In returns the text in color c.
func (t Text) In(c color.NRGBA) Text { t.Color = c; return t }

// Weight returns the text at weight w.
func (t Text) Weight(w font.Weight) Text { t.Style.Weight = w; return t }

// Size returns the text at size s.
func (t Text) Size(s unit.Sp) Text { t.Style.Size = s; return t }
