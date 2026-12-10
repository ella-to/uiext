// Package vazirmatn embeds vazirmatn, for Persian and Arabic. It is a variable font: Gio draws its default (regular) instance at every weight
// (SIL Open Font License 1.1, see OFL.txt).
package vazirmatn

import (
	_ "embed"
	"sync"

	"gioui.org/font"

	"ella.to/uiext/fonts"
)

// Typeface is the name the faces are registered under.
const Typeface font.Typeface = "Vazirmatn"

var (
	//go:embed vazirmatn.ttf
	vazirmatn []byte
)

var load = sync.OnceValue(func() []font.FontFace {
	return fonts.AtWeights(fonts.Load(
		fonts.Face{Data: vazirmatn, Typeface: Typeface, Weight: font.Normal, Style: font.Regular},
	), nil)
})

// Collection is the family's faces, parsed once, registered at every
// weight (see fonts.AtWeights) so bold text in its script draws too.
func Collection() []font.FontFace { return load() }
