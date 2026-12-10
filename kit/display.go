package kit

import (
	"image"
	"image/color"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"ella.to/uiext/draw"
	"ella.to/uiext/icon"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

// AvatarStyle is a person's or a group's picture: a photo, or initials (or
// an icon) on a gradient picked from a seed, with an optional presence
// dot.
type AvatarStyle struct {
	Name string // initials are made from it
	Size unit.Dp
	// Square rounds a square instead of drawing a circle (groups,
	// channels).
	Square   bool
	Gradient draw.Gradient
	Text     color.NRGBA
	// Icon replaces the initials.
	Icon icon.Icon
	// Image replaces the gradient and initials (a photo, already cropped
	// square).
	Image *paint.ImageOp
	// Online draws a presence dot at the bottom end, ringed by Ring.
	Online      bool
	OnlineColor color.NRGBA
	Ring        color.NRGBA

	th *theme.Theme
}

// Avatar makes an avatar for name; seed picks its colours (an id, so a
// renamed contact keeps them; "" uses name).
func Avatar(th *theme.Theme, name, seed string) AvatarStyle {
	if seed == "" {
		seed = name
	}
	return AvatarStyle{
		Name: name, Size: 44, Gradient: th.Palette.AvatarFor(seed), Text: color.NRGBA{255, 255, 255, 255},
		OnlineColor: th.Palette.Success.Fg, Ring: th.Palette.Surface, th: th,
	}
}

// Layout draws the avatar.
func (a AvatarStyle) Layout(gtx C) D {
	s := gtx.Dp(a.Size)
	r := draw.Rect(image.Pt(s, s))
	rad := s / 2
	if a.Square {
		rad = s * 32 / 100
	}
	if a.Image != nil {
		func() {
			defer draw.RRect(r, draw.Uniform(rad)).Push(gtx.Ops).Pop()
			// Fill the circle, cropping the photo's longer side.
			if sz := a.Image.Size(); sz.X > 0 && sz.Y > 0 {
				sc := float32(s) / float32(min(sz.X, sz.Y))
				off := f32.Pt((float32(s)-float32(sz.X)*sc)/2, (float32(s)-float32(sz.Y)*sc)/2)
				defer op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(sc, sc)).Offset(off)).Push(gtx.Ops).Pop()
			}
			a.Image.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
		}()
	} else {
		draw.FillGradient(gtx, draw.RRect(r, draw.Uniform(rad)), a.Gradient)
		cg := gtx
		cg.Constraints = layout.Exact(r.Max)
		if a.Icon != nil {
			layout.Center.Layout(cg, icon.Widget(a.Icon, a.Size/2, a.Text))
		} else {
			ts := theme.TextStyle{Size: unit.Sp(float32(a.Size) * 0.38), Weight: font.Bold}
			layout.Center.Layout(cg, a.th.Text(ts, Initials(a.Name)).In(a.Text).Layout)
		}
	}
	if a.Online {
		d := max(gtx.Dp(10), s*3/10)
		ring := max(1, gtx.Dp(2))
		x := layoutx.Mirror(gtx, s-d, d, s)
		o := image.Rect(x, s-d, x+d, s)
		draw.Fill(gtx, o, d/2, a.Ring)
		draw.Fill(gtx, o.Inset(ring), (d-2*ring)/2, a.OnlineColor)
	}
	return D{Size: r.Max}
}

// Initials are up to two capital letters from a name: the first letters
// of its first and last words ("Ada Lovelace" is "AL"), "?" for none.
func Initials(name string) string {
	parts := strings.FieldsFunc(name, func(r rune) bool { return unicode.IsSpace(r) || r == '.' || r == '_' || r == '-' })
	if len(parts) == 0 {
		return "?"
	}
	first, _ := utf8.DecodeRuneInString(parts[0])
	out := string(unicode.ToUpper(first))
	if len(parts) > 1 {
		last, _ := utf8.DecodeRuneInString(parts[len(parts)-1])
		out += string(unicode.ToUpper(last))
	}
	return out
}

// CountStyle is an unread counter: a small pill of a number ("99+" past
// Max).
type CountStyle struct {
	N          int
	Max        int
	Background color.NRGBA
	Gradient   draw.Gradient
	Text       color.NRGBA
	TextStyle  theme.TextStyle

	th *theme.Theme
}

// Count makes a counter of n in the primary fill.
func Count(th *theme.Theme, n int) CountStyle {
	ts := th.Type.Caption
	ts.Size, ts.Weight, ts.LineHeight = 12, font.Bold, 0
	return CountStyle{N: n, Max: 99, Background: th.Palette.Primary, Gradient: th.Palette.PrimaryGradient, Text: th.Palette.OnPrimary, TextStyle: ts, th: th}
}

// Layout draws the counter; nothing for 0.
func (c CountStyle) Layout(gtx C) D {
	if c.N <= 0 {
		return D{}
	}
	s := strconv.Itoa(c.N)
	if c.Max > 0 && c.N > c.Max {
		s = strconv.Itoa(c.Max) + "+"
	}
	s = c.th.Language.Digits(s)
	m := gtx.Dp(20)
	return draw.Behind(gtx, func(gtx C) D {
		gtx.Constraints.Min = image.Pt(m, m)
		return layout.Center.Layout(gtx, func(gtx C) D {
			return layoutx.Symmetric(1, 6).Layout(gtx, c.th.Text(c.TextStyle, s).In(c.Text).Layout)
		})
	}, func(gtx C, sz image.Point) {
		draw.Paint(gtx, draw.Rect(sz), draw.Uniform(sz.Y/2), c.Background, c.Gradient)
	})
}

// TagStyle is a small label on a soft tone ("admin", "read only",
// "Pro").
type TagStyle struct {
	Label     string
	Tone      theme.Tone
	Icon      icon.Icon
	TextStyle theme.TextStyle
	// Pill rounds the ends fully; otherwise the theme's small radius.
	Pill  bool
	Inset layoutx.Inset

	th *theme.Theme
}

// Tag makes a tag in tone. label is translated.
func Tag(th *theme.Theme, label string, tone theme.Tone) TagStyle {
	ts := th.Type.Caption
	ts.Size, ts.Weight, ts.LineHeight = 12, font.SemiBold, 0
	return TagStyle{Label: th.T(label), Tone: tone, TextStyle: ts, Pill: true, Inset: layoutx.Symmetric(3, 9), th: th}
}

// Layout draws the tag.
func (t TagStyle) Layout(gtx C) D {
	gtx.Constraints.Min = image.Point{}
	return draw.Behind(gtx, func(gtx C) D {
		return t.Inset.Layout(gtx, func(gtx C) D {
			var ws []layout.Widget
			if t.Icon != nil {
				ws = append(ws, icon.Widget(t.Icon, unit.Dp(float32(t.TextStyle.Size)*1.1), t.Tone.Fg))
			}
			ws = append(ws, t.th.Text(t.TextStyle, t.Label).In(t.Tone.Fg).One().Layout)
			return layoutx.HStack(gtx, 4, ws...)
		})
	}, func(gtx C, sz image.Point) {
		r := gtx.Dp(t.th.Shape.Small)
		if t.Pill {
			r = sz.Y / 2
		}
		draw.Fill(gtx, draw.Rect(sz), r, t.Tone.Bg)
	})
}

// TileStyle is an icon on a rounded square of soft colour: a thing's
// picture in a list, the art of an empty state, an app's logo.
type TileStyle struct {
	Icon icon.Icon
	Size unit.Dp
	Tone theme.Tone
	// Gradient replaces the tone's background (a logo).
	Gradient draw.Gradient
	// Glow draws a soft halo of the gradient's colour around the tile.
	Glow bool
	// Round makes a circle.
	Round bool
	// IconScale is the icon's size as a share of the tile's; zero is 0.5.
	IconScale float32
}

// Tile makes a tile of ic in tone.
func Tile(th *theme.Theme, ic icon.Icon, tone theme.Tone) TileStyle {
	return TileStyle{Icon: ic, Size: 44, Tone: tone}
}

// Logo makes a glowing tile of ic on the primary gradient (or colour).
func Logo(th *theme.Theme, ic icon.Icon) TileStyle {
	g := th.Palette.PrimaryGradient
	if g.IsZero() {
		g = draw.Gradient{From: th.Palette.Primary, To: th.Palette.Primary}
	}
	// Glow suits gradients; a solid mark (Paper's ink) stands plain.
	glow := !th.Palette.PrimaryGradient.IsZero()
	return TileStyle{Icon: ic, Size: 72, Tone: theme.Tone{Fg: th.Palette.OnPrimary}, Gradient: g, Glow: glow, IconScale: .46}
}

// Layout draws the tile.
func (t TileStyle) Layout(gtx C) D {
	px := gtx.Dp(t.Size)
	sz := image.Pt(px, px)
	r := px * 3 / 10
	if t.Round {
		r = px / 2
	}
	if t.Glow {
		c := t.Gradient.From
		if t.Gradient.IsZero() {
			c = t.Tone.Bg
		}
		draw.Glow(gtx, sz, r, draw.Alpha(c, 9), 8, 6)
	}
	draw.Paint(gtx, draw.Rect(sz), draw.Uniform(r), t.Tone.Bg, t.Gradient)
	scale := t.IconScale
	if scale == 0 {
		scale = .5
	}
	gtx.Constraints = layout.Exact(sz)
	return layout.Center.Layout(gtx, icon.Widget(t.Icon, unit.Dp(float32(t.Size)*scale), t.Tone.Fg))
}

// Dot draws a small status dot.
func Dot(gtx C, size unit.Dp, c color.NRGBA) D {
	px := gtx.Dp(size)
	draw.Circle(gtx, px, c)
	return D{Size: image.Pt(px, px)}
}

// IsEmoji reports whether r is an emoji or part of one.
func IsEmoji(r rune) bool {
	return r >= 0x1F000 || (r >= 0x2600 && r <= 0x27BF) || (r >= 0x2B00 && r <= 0x2BFF) || r == 0xFE0F || r == 0x200D
}

// EmojiSpaces narrows the space after an emoji: an emoji font's own space
// glyph is as wide as an emoji. For display only.
func EmojiSpaces(s string) string {
	var b []rune
	prev := rune(0)
	for i, r := range s {
		if r == ' ' && IsEmoji(prev) {
			if b == nil {
				b = []rune(s[:i])
			}
			r = ' '
		}
		if b != nil {
			b = append(b, r)
		}
		prev = r
	}
	if b == nil {
		return s
	}
	return string(b)
}
