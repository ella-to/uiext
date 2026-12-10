// Package inter embeds the Inter typeface: Regular, SemiBold, Bold and ExtraBold
// (SIL Open Font License 1.1, see OFL.txt).
package inter

import (
	_ "embed"
	"sync"

	"gioui.org/font"

	"ella.to/uiext/fonts"
)

// Typeface is the name the faces are registered under.
const Typeface font.Typeface = "Inter"

var (
	//go:embed Inter-Regular.ttf
	interRegular []byte
	//go:embed Inter-SemiBold.ttf
	interSemiBold []byte
	//go:embed Inter-Bold.ttf
	interBold []byte
	//go:embed Inter-ExtraBold.ttf
	interExtraBold []byte
)

var load = sync.OnceValue(func() []font.FontFace {
	return fonts.Load(
		fonts.Face{Data: interRegular, Typeface: Typeface, Weight: font.Normal, Style: font.Regular},
		fonts.Face{Data: interSemiBold, Typeface: Typeface, Weight: font.SemiBold, Style: font.Regular},
		fonts.Face{Data: interBold, Typeface: Typeface, Weight: font.Bold, Style: font.Regular},
		fonts.Face{Data: interExtraBold, Typeface: Typeface, Weight: font.ExtraBold, Style: font.Regular},
	)
})

// Collection is the family's faces, parsed once.
func Collection() []font.FontFace { return load() }
