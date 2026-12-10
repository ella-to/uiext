// Package jetbrainsmono embeds JetBrains Mono, Regular and Bold, for codes, numbers and kickers
// (SIL Open Font License 1.1, see OFL.txt).
package jetbrainsmono

import (
	_ "embed"
	"sync"

	"gioui.org/font"

	"ella.to/uiext/fonts"
)

// Typeface is the name the faces are registered under.
const Typeface font.Typeface = "JetBrains Mono"

var (
	//go:embed JetBrainsMono-Regular.ttf
	jetBrainsMonoRegular []byte
	//go:embed JetBrainsMono-Bold.ttf
	jetBrainsMonoBold []byte
)

var load = sync.OnceValue(func() []font.FontFace {
	return fonts.Load(
		fonts.Face{Data: jetBrainsMonoRegular, Typeface: Typeface, Weight: font.Normal, Style: font.Regular},
		fonts.Face{Data: jetBrainsMonoBold, Typeface: Typeface, Weight: font.Bold, Style: font.Regular},
	)
})

// Collection is the family's faces, parsed once.
func Collection() []font.FontFace { return load() }
