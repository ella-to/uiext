// Package vazirmatn embeds Vazirmatn, a typeface for Persian and Arabic
// (SIL Open Font License 1.1, see OFL.txt).
//
// Vazirmatn is a variable font: one file holds every weight. Collection
// registers its instance at each weight interfaces use (fonts.LoadVariable),
// so bold Persian draws bold.
package vazirmatn

import (
	_ "embed"
	"sync"

	"gioui.org/font"

	"ella.to/uiext/fonts"
)

// Typeface is the name the faces are registered under.
const Typeface font.Typeface = "Vazirmatn"

//go:embed Vazirmatn.ttf
var data []byte

var load = sync.OnceValue(func() []font.FontFace {
	return fonts.MustLoadVariable(data, Typeface, font.Regular, nil)
})

// Collection is the family at every weight in fonts.Weights, parsed once.
func Collection() []font.FontFace { return load() }
