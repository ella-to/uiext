// Package fonts loads embedded font files into Gio font faces. Its
// subpackages each embed one family under the SIL Open Font License (see
// the OFL.txt beside each), so an app pays only for the families it
// imports:
//
//	inter            Inter: Regular, SemiBold, Bold, ExtraBold
//	instrumentserif  Instrument Serif: Regular and Italic (display titles)
//	jetbrainsmono    JetBrains Mono: Regular and Bold (codes, numbers)
//	notoemoji        Noto Emoji, monochrome (emoji everywhere, the web too)
//	vazirmatn        Vazirmatn (Persian and Arabic)
//
// Combine them with theme.WithFonts or theme.WithSystemFonts:
//
//	th := theme.New(theme.PaperLight(), theme.WithFonts(
//		fonts.Join(inter.Collection(), instrumentserif.Collection(), jetbrainsmono.Collection())...))
package fonts

import (
	"fmt"

	"gioui.org/font"
	"gioui.org/font/opentype"
)

// Face describes one embedded font file.
type Face struct {
	Data     []byte
	Typeface font.Typeface
	Weight   font.Weight
	Style    font.Style
}

// Load parses faces into a collection. Embedded fonts only fail to parse
// when the build is broken, so it panics on error.
func Load(faces ...Face) []font.FontFace {
	var out []font.FontFace
	for _, f := range faces {
		coll, err := opentype.ParseCollection(f.Data)
		if err != nil {
			panic(fmt.Sprintf("fonts: %s: %v", f.Typeface, err))
		}
		for _, ff := range coll {
			ff.Font.Typeface = f.Typeface
			ff.Font.Weight = f.Weight
			ff.Font.Style = f.Style
			out = append(out, ff)
		}
	}
	return out
}

// Join concatenates collections.
func Join(colls ...[]font.FontFace) []font.FontFace {
	var out []font.FontFace
	for _, c := range colls {
		out = append(out, c...)
	}
	return out
}

// Weights are the weights interfaces use, Normal to Black.
var Weights = []font.Weight{font.Normal, font.Medium, font.SemiBold, font.Bold, font.ExtraBold, font.Black}

// AtWeights registers each face of coll again at every weight in ws
// (Weights when nil). Gio's shaper does not fall back to another weight
// of a typeface for glyphs the requested weight's font lacks: a font that
// fills in a script (Persian, emoji) must be registered at every weight
// the interface uses, or bold text in that script draws as boxes. The
// glyphs are drawn at the face's own weight.
func AtWeights(coll []font.FontFace, ws []font.Weight) []font.FontFace {
	if ws == nil {
		ws = Weights
	}
	var out []font.FontFace
	for _, f := range coll {
		for _, w := range ws {
			g := f
			g.Font.Weight = w
			out = append(out, g)
		}
	}
	return out
}
