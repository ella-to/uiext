package i18n

import (
	"unicode"

	"gioui.org/io/system"
	"gioui.org/layout"
)

// IsRTL reports whether gtx lays out right to left.
func IsRTL(gtx layout.Context) bool {
	return gtx.Locale.Direction.Progression() == system.TowardOrigin
}

// DirectionOf is the direction of s from its first strong letter: right
// to left for Arabic, Hebrew and related scripts, left to right for other
// letters. ok is false when s has no letters.
func DirectionOf(s string) (dir system.TextDirection, ok bool) {
	for _, r := range s {
		switch {
		case unicode.In(r, unicode.Arabic, unicode.Hebrew, unicode.Syriac, unicode.Thaana, unicode.Nko):
			return system.RTL, true
		case unicode.IsLetter(r):
			return system.LTR, true
		}
	}
	return system.LTR, false
}

// OwnDirection returns gtx set to lay out text that is not the
// interface's (a message, a name) in its own direction: a Persian message
// reads right to left in an English interface, an English one left to
// right in a Persian interface. Use it for a single label or field only:
// rows inside it would mirror too.
func OwnDirection(gtx layout.Context, s string) layout.Context {
	if d, ok := DirectionOf(s); ok {
		gtx.Locale.Direction = d
	}
	return gtx
}
