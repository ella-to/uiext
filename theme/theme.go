// Package theme is how a uiext interface looks and feels: its Palette
// (colours by role), Typography (typefaces and text roles), Shape (corner
// radii) and Feel (how controls respond to a press, what shadows they
// cast, how tall they are), with the text shaper, the interface language
// and the animation state components keep.
//
// A Look bundles a palette, typography, shape and feel. Two families of
// looks ship ready to use — Aurora (violet gradients on cool greys) and
// Paper (ink on paper with a stamp-red accent) — each light and dark;
// change any field of a Look before making a Theme to make it your own:
//
//	look := theme.AuroraDark()
//	look.Palette.Accent = draw.RGB(0x0ea5e9)
//	th := theme.New(look, theme.WithFonts(inter.Collection()...))
//
// Switch looks at run time (light and dark mode) with Theme.SetLook: the
// shaper, language and animation state stay.
package theme

import (
	"image/color"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"ella.to/uiext/animation"
	"ella.to/uiext/i18n"
)

// Shape is a theme's corner radii and line widths.
type Shape struct {
	Small, Medium, Large, XLarge unit.Dp // tags; fields and buttons; cards; sheets
	Border                       unit.Dp // outlines of fields and cards
	Focus                        unit.Dp // a focused field's outline
}

// Press is how a control answers a press.
type Press uint8

const (
	PressDim     Press = iota // a dark wash over the control
	PressSqueeze              // the control gives a little, scaling down
	PressSink                 // the control sinks into its offset shadow
)

// ButtonShadow is the shadow under filled buttons.
type ButtonShadow uint8

const (
	ShadowNone   ButtonShadow = iota
	ShadowSoft                // a soft drop shadow
	ShadowOffset              // a solid block offset down and to the end: a printed, stamped look
)

// Feel is how controls behave and are built, beyond colour.
type Feel struct {
	Press        Press
	ButtonShadow ButtonShadow
	// OffsetColor is the block under ShadowOffset buttons; zero is Accent.
	OffsetColor color.NRGBA
	// CardShadow casts soft shadows under cards (light palettes look best);
	// CardBorder outlines them.
	CardShadow, CardBorder bool
	// ControlHeight is the height of buttons and fields; SmallControl of
	// their compact variants.
	ControlHeight, SmallControl unit.Dp
	// FingerSize is the minimum size of a touch target.
	FingerSize unit.Dp
	// SectionUpper draws section headings in capitals.
	SectionUpper bool
}

// Look is a complete visual style: a palette, typography, shape and feel.
type Look struct {
	Name    string
	Palette Palette
	Type    Typography
	Shape   Shape
	Feel    Feel
}

// Theme is what components draw with. Make one with New and keep it for
// the life of the window; it is not safe for concurrent use.
type Theme struct {
	Look
	// Shaper shapes all text.
	Shaper *text.Shaper
	// Language translates interface text and gives the layout direction;
	// nil is English.
	Language *i18n.Language
	// Anim keeps the animation state of components (switch knobs,
	// segmented highlights) by their widget state.
	Anim animation.Store

	material *material.Theme
}

// Option configures a Theme made by New.
type Option func(*Theme)

// WithShaper uses s to shape text.
func WithShaper(s *text.Shaper) Option { return func(t *Theme) { t.Shaper = s } }

// WithFonts shapes text with faces only (no system fonts): embed the
// fonts a look names (see the fonts packages) for the same text on
// every platform.
func WithFonts(faces ...font.FontFace) Option {
	return func(t *Theme) { t.Shaper = text.NewShaper(text.NoSystemFonts(), text.WithCollection(faces)) }
}

// WithSystemFonts shapes text with faces first, falling back to the
// platform's fonts for other scripts and emoji.
func WithSystemFonts(faces ...font.FontFace) Option {
	return func(t *Theme) { t.Shaper = text.NewShaper(text.WithCollection(faces)) }
}

// WithLanguage sets the interface language.
func WithLanguage(l *i18n.Language) Option { return func(t *Theme) { t.Language = l } }

// New makes a theme of look. Without a font option it shapes text with
// Gio's Go fonts.
func New(look Look, opts ...Option) *Theme {
	t := &Theme{Look: look}
	for _, o := range opts {
		o(t)
	}
	if t.Shaper == nil {
		t.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	}
	return t
}

// SetLook changes the look (light to dark, another brand), keeping the
// shaper, the language and the animation state.
func (t *Theme) SetLook(look Look) { t.Look = look }

// T translates interface text into the theme's language.
func (t *Theme) T(s string) string { return t.Language.T(s) }

// Tf translates a format and fills it in.
func (t *Theme) Tf(format string, args ...any) string { return t.Language.Tf(format, args...) }

// RTL reports whether the theme's language is written right to left.
func (t *Theme) RTL() bool { return t.Language != nil && t.Language.RTL }

// Frame prepares gtx for a frame of this theme: its locale (language and
// direction) is the theme's language. Call it at the top of each frame.
func (t *Theme) Frame(gtx layout.Context) layout.Context {
	gtx.Locale = t.Language.Locale()
	return gtx
}

// Text makes a run of text in a style, in the theme's text colour. The
// text is not translated: use Label for interface text.
func (t *Theme) Text(style TextStyle, s string) Text {
	return Text{Style: style, Color: t.Palette.Text, Text: s, shaper: t.Shaper, typo: &t.Type}
}

// Label is Text with s translated into the theme's language.
func (t *Theme) Label(style TextStyle, s string) Text { return t.Text(style, t.T(s)) }

// Muted is caption-style text in the muted colour, translated.
func (t *Theme) Muted(s string) Text {
	l := t.Label(t.Type.Caption, s)
	l.Color = t.Palette.Muted
	return l
}

// Font is the font.Font of a text style.
func (t *Theme) Font(s TextStyle) font.Font { return t.Type.Font(s) }

// Material is a material.Theme kept in step with this theme, for Gio's
// material widgets used beside uiext's (an Editor, a Slider).
func (t *Theme) Material() *material.Theme {
	if t.material == nil {
		t.material = material.NewTheme()
	}
	m := t.material
	m.Shaper = t.Shaper
	p := &t.Palette
	m.Palette = material.Palette{Bg: p.Background, Fg: p.Text, ContrastBg: p.Accent, ContrastFg: p.OnAccent}
	m.TextSize = t.Type.Body.Size
	m.Face = t.Type.Sans
	m.FingerSize = t.Feel.FingerSize
	return m
}

// OffsetColor is the colour of ShadowOffset blocks.
func (t *Theme) OffsetColor() color.NRGBA {
	if t.Feel.OffsetColor != (color.NRGBA{}) {
		return t.Feel.OffsetColor
	}
	return t.Palette.Accent
}
