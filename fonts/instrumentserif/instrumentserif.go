// Package instrumentserif embeds Instrument Serif, Regular and Italic, a display serif for titles
// (SIL Open Font License 1.1, see OFL.txt).
package instrumentserif

import (
	_ "embed"
	"sync"

	"gioui.org/font"

	"ella.to/uiext/fonts"
)

// Typeface is the name the faces are registered under.
const Typeface font.Typeface = "Instrument Serif"

var (
	//go:embed InstrumentSerif-Regular.ttf
	instrumentSerifRegular []byte
	//go:embed InstrumentSerif-Italic.ttf
	instrumentSerifItalic []byte
)

var load = sync.OnceValue(func() []font.FontFace {
	return fonts.Load(
		fonts.Face{Data: instrumentSerifRegular, Typeface: Typeface, Weight: font.Normal, Style: font.Regular},
		fonts.Face{Data: instrumentSerifItalic, Typeface: Typeface, Weight: font.Normal, Style: font.Italic},
	)
})

// Collection is the family's faces, parsed once.
func Collection() []font.FontFace { return load() }
