// Package notoemoji embeds Noto Emoji, monochrome emoji that draw the
// same on every platform, the web too (SIL Open Font License 1.1, see
// OFL.txt).
package notoemoji

import (
	_ "embed"
	"sync"

	"gioui.org/font"

	"ella.to/uiext/fonts"
)

// Typeface is the name the faces are registered under.
const Typeface font.Typeface = "Noto Emoji"

//go:embed NotoEmoji.ttf
var data []byte

var load = sync.OnceValue(func() []font.FontFace {
	// Noto Emoji is a variable font too: its instance at each weight.
	return fonts.MustLoadVariable(data, Typeface, font.Regular, nil)
})

// Collection is the family at every weight in fonts.Weights, parsed once,
// so emoji in bold text draw too.
func Collection() []font.FontFace { return load() }
