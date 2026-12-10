package theme

import (
	"image/color"

	"gioui.org/font"

	"ella.to/uiext/draw"
)

var rgb = draw.RGB

// --- Aurora: violet gradients on cool greys ----------------------------------

// auroraType is Aurora's typography: the platform's (or Go's) sans
// throughout, bold titles.
func auroraType() Typography {
	return Typography{
		Mono:     "Go Mono",
		Display:  TextStyle{Size: 30, Weight: font.Bold},
		Title:    TextStyle{Size: 20, Weight: font.Bold},
		Headline: TextStyle{Size: 17, Weight: font.SemiBold},
		Body:     TextStyle{Size: 16},
		Label:    TextStyle{Size: 15, Weight: font.SemiBold},
		Caption:  TextStyle{Size: 13, LineHeight: 1.3},
		Overline: TextStyle{Size: 13, Weight: font.SemiBold},
		Code:     TextStyle{Size: 14, Family: Mono},
	}
}

func auroraShape() Shape {
	return Shape{Small: 8, Medium: 14, Large: 18, XLarge: 22, Border: 1, Focus: 1}
}

func auroraFeel() Feel {
	return Feel{
		Press: PressDim, ButtonShadow: ShadowNone, CardBorder: true,
		ControlHeight: 46, SmallControl: 38, FingerSize: 44,
	}
}

var auroraAvatars = []draw.Gradient{
	{From: rgb(0x6366f1), To: rgb(0x8b5cf6)}, {From: rgb(0xec4899), To: rgb(0xf43f5e)},
	{From: rgb(0x14b8a6), To: rgb(0x06b6d4)}, {From: rgb(0xf59e0b), To: rgb(0xef4444)},
	{From: rgb(0x22c55e), To: rgb(0x14b8a6)}, {From: rgb(0x3b82f6), To: rgb(0x6366f1)},
	{From: rgb(0xa855f7), To: rgb(0xec4899)}, {From: rgb(0x0ea5e9), To: rgb(0x22c55e)},
}

// AuroraDark is a deep night palette with a violet accent and gradient
// primary actions.
func AuroraDark() Look {
	accent := rgb(0x7c6cff)
	return Look{
		Name: "aurora-dark",
		Palette: Palette{
			Dark:       true,
			Background: rgb(0x0b0d14), Surface: rgb(0x10131c), Card: rgb(0x161a25), Field: rgb(0x1d2230),
			Hover: rgb(0x232938), Border: color.NRGBA{255, 255, 255, 18},
			Text: rgb(0xeef0f6), TextSecondary: rgb(0xc9cedb), Muted: rgb(0x8b93a7), Faint: rgb(0x5c6478),
			Primary: rgb(0x6d5dfc), OnPrimary: rgb(0xffffff),
			PrimaryGradient: draw.Gradient{From: rgb(0x6d5dfc), To: rgb(0xa855f7)},
			Accent:          accent, AccentSoft: color.NRGBA{124, 108, 255, 41}, OnAccent: rgb(0xffffff),
			Success: Tone{rgb(0x34d399), color.NRGBA{52, 211, 153, 36}},
			Warning: Tone{rgb(0xfbbf24), color.NRGBA{251, 191, 36, 36}},
			Danger:  Tone{rgb(0xf87171), color.NRGBA{248, 113, 113, 30}},
			Info:    Tone{rgb(0x7dd3fc), color.NRGBA{125, 211, 252, 32}},
			Scrim:   color.NRGBA{4, 5, 10, 170}, Shadow: color.NRGBA{}, Selection: color.NRGBA{124, 108, 255, 90},
			Tones: []Tone{
				{rgb(0xa5b4fc), color.NRGBA{99, 102, 241, 40}}, {rgb(0xf9a8d4), color.NRGBA{236, 72, 153, 40}},
				{rgb(0x5eead4), color.NRGBA{20, 184, 166, 40}}, {rgb(0xfcd34d), color.NRGBA{245, 158, 11, 40}},
				{rgb(0x86efac), color.NRGBA{34, 197, 94, 40}}, {rgb(0xc4b5fd), color.NRGBA{168, 85, 247, 40}},
			},
			Avatars: auroraAvatars,
		},
		Type:  auroraType(),
		Shape: auroraShape(),
		Feel:  auroraFeel(),
	}
}

// AuroraLight is Aurora's accent on the light greys of the phones' light
// mode, with text dark enough to read on white.
func AuroraLight() Look {
	l := AuroraDark()
	l.Name = "aurora-light"
	l.Palette = Palette{
		Background: rgb(0xf2f3f7), Surface: rgb(0xffffff), Card: rgb(0xf4f5f9), Field: rgb(0xe9ebf1),
		Hover: rgb(0xe2e5ed), Border: color.NRGBA{12, 16, 32, 26},
		Text: rgb(0x12141c), TextSecondary: rgb(0x343a4a), Muted: rgb(0x5d6577), Faint: rgb(0x9299aa),
		Primary: rgb(0x6d5dfc), OnPrimary: rgb(0xffffff),
		PrimaryGradient: draw.Gradient{From: rgb(0x6d5dfc), To: rgb(0xa855f7)},
		Accent:          rgb(0x6a5af9), AccentSoft: color.NRGBA{106, 90, 249, 30}, OnAccent: rgb(0xffffff),
		Success: Tone{rgb(0x059669), color.NRGBA{5, 150, 105, 28}},
		Warning: Tone{rgb(0xd97706), color.NRGBA{217, 119, 6, 28}},
		Danger:  Tone{rgb(0xdc2626), color.NRGBA{220, 38, 38, 24}},
		Info:    Tone{rgb(0x0284c7), color.NRGBA{2, 132, 199, 24}},
		Scrim:   color.NRGBA{12, 14, 24, 110}, Shadow: color.NRGBA{12, 14, 24, 0}, Selection: color.NRGBA{106, 90, 249, 70},
		Tones: []Tone{
			{rgb(0x4f46e5), rgb(0xe0e7ff)}, {rgb(0xdb2777), rgb(0xfce7f3)}, {rgb(0x0d9488), rgb(0xccfbf1)},
			{rgb(0xb45309), rgb(0xfef3c7)}, {rgb(0x15803d), rgb(0xdcfce7)}, {rgb(0x7e22ce), rgb(0xf3e8ff)},
		},
		Avatars: auroraAvatars,
	}
	return l
}

// --- Paper: ink on paper, a stamp-red accent ---------------------------------

// Typeface names used by the Paper looks. Load them with the fonts/inter,
// fonts/instrumentserif and fonts/jetbrainsmono packages; without them
// the shaper falls back to its default font.
const (
	Inter           font.Typeface = "Inter"
	InstrumentSerif font.Typeface = "Instrument Serif"
	JetBrainsMono   font.Typeface = "JetBrains Mono"
)

// paperType: Inter for words, Instrument Serif for titles (set a quarter
// larger: it is narrow and small for its size), JetBrains Mono for codes
// and the capitals above sections.
func paperType() Typography {
	return Typography{
		Sans: Inter, Serif: InstrumentSerif, Mono: JetBrainsMono,
		Display:  TextStyle{Size: 40, Family: Serif, LineHeight: 1.02},
		Title:    TextStyle{Size: 30, Family: Serif, LineHeight: 1.02},
		Headline: TextStyle{Size: 17, Weight: font.SemiBold},
		Body:     TextStyle{Size: 16},
		Label:    TextStyle{Size: 16.5, Weight: font.SemiBold},
		Caption:  TextStyle{Size: 14.5, LineHeight: 1.35},
		Overline: TextStyle{Size: 12.5, Weight: font.Bold, Family: Mono, Upper: true},
		Code:     TextStyle{Size: 15, Family: Mono},
	}
}

func paperShape() Shape {
	return Shape{Small: 8, Medium: 12, Large: 16, XLarge: 28, Border: 1.2, Focus: 2}
}

// PaperLight is warm paper, near-black ink and a stamp-red accent; primary
// buttons are ink sitting on an offset block of red.
func PaperLight() Look {
	stamp := rgb(0xC8321F)
	return Look{
		Name: "paper-light",
		Palette: Palette{
			Background: rgb(0xF2EEE3), Surface: rgb(0xF2EEE3), Card: rgb(0xFBF9F3), Field: rgb(0xE9E3D4),
			Hover: rgb(0xE3DCCB), Border: rgb(0xD6CFBE),
			Text: rgb(0x161512), TextSecondary: rgb(0x3A3732), Muted: rgb(0x5E5A50), Faint: rgb(0x9A9486),
			Primary: rgb(0x161512), OnPrimary: rgb(0xF2EEE3),
			Accent: stamp, AccentSoft: rgb(0xF6DDD6), OnAccent: rgb(0xFFFFFF),
			Success: Tone{rgb(0x1F7A4D), rgb(0xDCEFE3)},
			Warning: Tone{rgb(0xA86412), rgb(0xF7E7CF)},
			Danger:  Tone{stamp, rgb(0xF6DDD6)},
			Info:    Tone{rgb(0x2457C5), rgb(0xDFE7FA)},
			Scrim:   color.NRGBA{10, 9, 8, 0x6b}, Shadow: rgb(0x161512), Selection: color.NRGBA{36, 87, 197, 0x55},
			Tones: []Tone{
				{rgb(0x2457C5), rgb(0xDFE7FA)}, {rgb(0x1F7A4D), rgb(0xDCEFE3)}, {rgb(0xA86412), rgb(0xF7E7CF)},
				{rgb(0x6E3FC2), rgb(0xECE3FB)}, {stamp, rgb(0xF6DDD6)},
			},
		},
		Type:  paperType(),
		Shape: paperShape(),
		Feel: Feel{
			Press: PressSqueeze, ButtonShadow: ShadowOffset, CardShadow: true, CardBorder: true,
			ControlHeight: 52, SmallControl: 42, FingerSize: 44, SectionUpper: true,
		},
	}
}

// PaperDark is Paper at night: warm charcoal, light ink, a brighter stamp.
func PaperDark() Look {
	l := PaperLight()
	l.Name = "paper-dark"
	stamp := rgb(0xFF5A44)
	l.Palette = Palette{
		Dark:       true,
		Background: rgb(0x121110), Surface: rgb(0x121110), Card: rgb(0x1C1B19), Field: rgb(0x29271F),
		Hover: rgb(0x33302A), Border: rgb(0x2E2C28),
		Text: rgb(0xECE7DA), TextSecondary: rgb(0xD3CEC2), Muted: rgb(0xA39E91), Faint: rgb(0x6B675E),
		Primary: rgb(0xECE7DA), OnPrimary: rgb(0x121110),
		Accent: stamp, AccentSoft: rgb(0x3A1E19), OnAccent: rgb(0xFFFFFF),
		Success: Tone{rgb(0x5FCB92), rgb(0x17301F)},
		Warning: Tone{rgb(0xE8A54F), rgb(0x33270F)},
		Danger:  Tone{stamp, rgb(0x3A1E19)},
		Info:    Tone{rgb(0x7FA6F5), rgb(0x18233A)},
		Scrim:   color.NRGBA{0, 0, 0, 0x8b}, Shadow: rgb(0x000000), Selection: color.NRGBA{127, 166, 245, 0x55},
		Tones: []Tone{
			{rgb(0x7FA6F5), rgb(0x18233A)}, {rgb(0x5FCB92), rgb(0x17301F)}, {rgb(0xE8A54F), rgb(0x33270F)},
			{rgb(0xB494F2), rgb(0x271D3A)}, {stamp, rgb(0x3A1E19)},
		},
	}
	l.Feel.CardShadow = false // shadows do not read on dark paper
	return l
}

// Looks lists the built-in looks by name.
func Looks() map[string]func() Look {
	return map[string]func() Look{
		"aurora-dark": AuroraDark, "aurora-light": AuroraLight,
		"paper-light": PaperLight, "paper-dark": PaperDark,
	}
}

// Pair is a light and a dark look of one style, for apps that follow the
// system's appearance.
type Pair struct{ Light, Dark func() Look }

// Aurora is the Aurora pair; Paper the Paper pair.
var (
	Aurora = Pair{Light: AuroraLight, Dark: AuroraDark}
	Paper  = Pair{Light: PaperLight, Dark: PaperDark}
)

// For is the pair's look for a dark or a light appearance.
func (p Pair) For(dark bool) Look {
	if dark {
		return p.Dark()
	}
	return p.Light()
}

// Appearance is a user's choice of light or dark: as the system, or one
// of them always. Stored as "", "light" or "dark".
type Appearance string

const (
	System Appearance = ""
	Light  Appearance = "light"
	Dark   Appearance = "dark"
)

// IsDark resolves the appearance given whether the system is dark.
func (a Appearance) IsDark(systemDark bool) bool {
	switch a {
	case Light:
		return false
	case Dark:
		return true
	}
	return systemDark
}
