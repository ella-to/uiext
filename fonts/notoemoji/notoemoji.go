// Package notoemoji embeds Noto Emoji, monochrome emoji that draw the same on every platform
// (SIL Open Font License 1.1, see OFL.txt).
package notoemoji

import (
	_ "embed"
	"sync"

	"gioui.org/font"

	"ella.to/uiext/fonts"
)

// Typeface is the name the faces are registered under.
const Typeface font.Typeface = "Noto Emoji"

var (
	//go:embed notoEmoji.ttf
	notoEmoji []byte
)

var load = sync.OnceValue(func() []font.FontFace {
	return fonts.AtWeights(fonts.Load(
		fonts.Face{Data: notoEmoji, Typeface: Typeface, Weight: font.Normal, Style: font.Regular},
	), nil)
})

// Collection is the family's faces, parsed once, registered at every
// weight (see fonts.AtWeights) so bold text in its script draws too.
func Collection() []font.FontFace { return load() }
