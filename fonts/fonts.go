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
