package theme

import (
	"hash/fnv"
	"image/color"

	"ella.to/uiext/draw"
)

// Tone is a colour and the soft background it sits on: a status (success,
// danger), a tag, a tile. Fg is for text and icons; Bg is a light wash of
// the same hue (or a dark one in dark palettes).
type Tone struct {
	Fg, Bg color.NRGBA
}

// Palette is a theme's colours, by role rather than by hue, so components
// never name a colour directly and a whole interface changes with its
// palette.
type Palette struct {
	// Dark reports whether this is a dark palette (light text).
	Dark bool

	Background color.NRGBA // behind everything: the screen
	Surface    color.NRGBA // bars, sheets, lists: what system bars match
	Card       color.NRGBA // cards and raised panels on the background
	Field      color.NRGBA // text fields, soft buttons, tracks, inactive switches
	Hover      color.NRGBA // hovered and pressed rows and buttons
	Border     color.NRGBA // hairlines, outlines, dividers

	Text          color.NRGBA // body text
	TextSecondary color.NRGBA // labels above fields, secondary lines
	Muted         color.NRGBA // hints, captions, inactive icons
	Faint         color.NRGBA // placeholders, disabled text, chevrons

	// Primary fills the main action (a primary button, a FAB); OnPrimary
	// is text and icons on it. When PrimaryGradient is set, primary fills
	// use the gradient instead.
	Primary, OnPrimary color.NRGBA
	PrimaryGradient    draw.Gradient

	// Accent highlights: links, a selected switch, focus rings, badges.
	// AccentSoft is a wash of it (selected rows); OnAccent is text on it.
	Accent, AccentSoft, OnAccent color.NRGBA

	Success, Warning, Danger, Info Tone

	Scrim     color.NRGBA // the backdrop behind modals
	Shadow    color.NRGBA // the hue of shadows (alpha ignored)
	Selection color.NRGBA // selected text

	// Tones are decorative tones for things that need a colour of their
	// own: tiles, tags, avatars (see ToneFor).
	Tones []Tone
	// Avatars are gradients for avatars by seed (see AvatarFor); empty
	// uses Tones.
	Avatars []draw.Gradient
}

// ToneFor picks a stable tone for seed (a name, an id, a folder), so the
// same thing always gets the same colour.
func (p *Palette) ToneFor(seed string) Tone {
	if len(p.Tones) == 0 {
		return Tone{Fg: p.Accent, Bg: p.AccentSoft}
	}
	return p.Tones[hash(seed)%uint32(len(p.Tones))]
}

// AvatarFor picks a stable gradient for seed.
func (p *Palette) AvatarFor(seed string) draw.Gradient {
	if len(p.Avatars) > 0 {
		return p.Avatars[hash(seed)%uint32(len(p.Avatars))]
	}
	t := p.ToneFor(seed)
	return draw.Gradient{From: t.Fg, To: draw.Mix(t.Fg, t.Bg, .35)}
}

// Tone returns the named status tone: "success", "warning", "danger",
// "info" or "accent"; anything else is a decorative tone for the name.
func (p *Palette) Tone(name string) Tone {
	switch name {
	case "success":
		return p.Success
	case "warning":
		return p.Warning
	case "danger":
		return p.Danger
	case "info":
		return p.Info
	case "accent":
		return Tone{Fg: p.Accent, Bg: p.AccentSoft}
	}
	return p.ToneFor(name)
}

// PrimaryFill paints like a primary fill: the gradient when set, else the
// solid Primary.
func (p *Palette) PrimaryFill() (color.NRGBA, draw.Gradient) { return p.Primary, p.PrimaryGradient }

func hash(s string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(s))
	return h.Sum32()
}
