# Theming

A theme is a **Look** plus the things that don't change when the look
does: the text shaper (fonts), the interface language, and the animation
state components keep.

```go
type Look struct {
	Name    string
	Palette Palette    // colours by role
	Type    Typography // typefaces and text roles
	Shape   Shape      // corner radii and line widths
	Feel    Feel       // how controls respond and are built
}
```

Components never name a colour, a size or a radius directly. They ask the
look, so changing the look changes the whole interface.

## The built-in looks

![Buttons in the four looks](images/kit-buttons.png)

| Look | Character |
|---|---|
| `theme.AuroraDark()`, `theme.AuroraLight()` | Cool greys, a violet accent, gradient primary actions, dim-on-press, 46 dp controls |
| `theme.PaperLight()`, `theme.PaperDark()` | Warm paper, near-black ink, a stamp-red accent, Instrument Serif titles, mono section kickers, buttons that squeeze and sink into an offset red block, 52 dp controls |

`theme.Aurora` and `theme.Paper` are `Pair`s of a light and a dark look:

```go
look := theme.Paper.For(dark)                 // dark: bool
look := theme.Paper.For(appearance.IsDark(systemDark))
```

`theme.Appearance` is a user's choice, stored as `""` (system), `"light"`
or `"dark"`. `IsDark(systemDark)` resolves it.

## Switching at run time

`th.SetLook(look)` changes the look and keeps the shaper, the language and
the animation state. It is cheap, so call it when the system's appearance
changes or the user picks another look. The next frame draws in the new
look.

```go
th.SetLook(theme.Aurora.For(systemDark))
```

## Making a look your own

Looks are plain values. Start from a built-in one and change what you
need:

```go
look := theme.AuroraDark()
look.Name = "acme-dark"
look.Palette.Accent = draw.RGB(0x0ea5e9)
look.Palette.AccentSoft = draw.Alpha(look.Palette.Accent, 40)
look.Palette.PrimaryGradient = draw.Gradient{From: draw.RGB(0x0284c7), To: draw.RGB(0x22d3ee)}
look.Shape.Medium = 10                 // squarer buttons and fields
look.Feel.Press = theme.PressSqueeze   // give a little when pressed
th := theme.New(look)
```

### Palette roles

| Role | Used for |
|---|---|
| `Background` | Behind everything |
| `Surface` | Bars, sheets, lists: what the system bars should match |
| `Card` | Cards and raised panels |
| `Field` | Text fields, soft buttons, tracks, inactive switches |
| `Hover` | Hovered and pressed rows and buttons |
| `Border` | Hairlines, outlines, dividers |
| `Text`, `TextSecondary`, `Muted`, `Faint` | Body text; field labels; hints and captions; placeholders and chevrons |
| `Primary`, `OnPrimary`, `PrimaryGradient` | The main action, and text on it. When the gradient is set, primary fills use it |
| `Accent`, `AccentSoft`, `OnAccent` | Links, the on state of switches, focus rings, selected rows |
| `Success`, `Warning`, `Danger`, `Info` | Status `Tone`s: a colour (`Fg`) and its soft background (`Bg`) |
| `Scrim`, `Shadow`, `Selection` | Behind modals; the hue of shadows; selected text |
| `Tones`, `Avatars` | Decorative tones and gradients picked by seed |

`Palette.ToneFor(seed)` and `Palette.AvatarFor(seed)` give the same thing
the same colour every time, for example by folder name or contact id.
`Palette.Tone("danger")` looks up a status tone by name.

### Typography

`Typography` names three typefaces (`Sans`, `Serif`, `Mono`, as registered
with the shaper) and eight text roles, each a `TextStyle` (size, weight,
family, italic, line height, upper case):

| Role | Aurora | Paper |
|---|---|---|
| `Display` | 30 bold | 40 Instrument Serif |
| `Title` | 20 bold | 30 Instrument Serif |
| `Headline` | 17 semibold | 17 semibold |
| `Body` | 16 | 16 |
| `Label` | 15 semibold | 16.5 semibold |
| `Caption` | 13 | 14.5 |
| `Overline` | 13 semibold | 12.5 bold mono, capitals |
| `Code` | 14 mono | 15 mono |

Draw text with `th.Label(th.Type.Title, "Settings")` (translated) or
`th.Text(style, s)` (as is). Both return a `theme.Text` you can refine:

```go
th.Text(th.Type.Body, msg).In(th.Palette.Muted).Lines(2).Layout(gtx)
th.Text(th.Type.Caption, name).One().Own().Layout(gtx) // one line, in its own direction
```

### Shape

`Shape.Small`, `Medium`, `Large` and `XLarge` are the radii of tags,
controls, cards and sheets. `Border` is the outline width of fields and
cards, and `Focus` is the width of a focused field's outline.

### Feel

| Field | Effect |
|---|---|
| `Press` | `PressDim` (a dark wash), `PressSqueeze` (scale down a few percent and darken), `PressSink` (neither: only the sink into an offset shadow) |
| `ButtonShadow` | `ShadowNone`, `ShadowSoft`, `ShadowOffset` (a solid block of `OffsetColor`, or of the accent, offset down and toward the reading end: Paper's stamped look; pressed, the button sinks onto it) |
| `CardShadow`, `CardBorder` | Whether cards cast a soft shadow and have an outline |
| `ControlHeight`, `SmallControl` | Heights of buttons and fields, and of their compact variants |
| `FingerSize` | The least size of a touch target |
| `SectionUpper` | Section headings in capitals |

## Fonts

Without a font option, `theme.New` uses Gio's Go fonts. To draw the same
on every platform, embed the fonts your look names:

```go
import (
	"ella.to/uiext/fonts"
	"ella.to/uiext/fonts/inter"
	"ella.to/uiext/fonts/instrumentserif"
	"ella.to/uiext/fonts/jetbrainsmono"
	"ella.to/uiext/fonts/notoemoji"
	"ella.to/uiext/fonts/vazirmatn"
)

th := theme.New(theme.PaperLight(), theme.WithFonts(fonts.Join(
	inter.Collection(), instrumentserif.Collection(), jetbrainsmono.Collection(),
	vazirmatn.Collection(), notoemoji.Collection(), // Persian and Arabic; emoji
)...))
```

- `theme.WithFonts` uses only the faces you give. `theme.WithSystemFonts`
  puts yours first and falls back to the platform's fonts for other
  scripts.
- The Aurora looks name no sans typeface, so they use the shaper's
  default. Set `look.Type.Sans = inter.Typeface` to use Inter.
- Gio does not fall back to another weight of a font for glyphs that the
  requested weight lacks. A font that fills in a script (Persian, emoji)
  must be registered at every weight the interface uses, or bold text in
  that script draws as boxes. The `vazirmatn` and `notoemoji` packages do
  this for you.
- `fonts.Load(fonts.Face{Data, Typeface, Weight, Style}…)` loads static
  fonts of your own: a file per weight.

### Variable fonts

A variable font holds every weight in one file. Gio draws such a font at
its default instance, so bold would draw regular. uiext picks the right
instance without patching Gio:

```go
faces := fonts.MustLoadVariable(data, "Brand Sans", font.Regular, nil) // every weight in fonts.Weights
face, err := fonts.Instance(data, font.SemiBold)                       // one instance
```

Vazirmatn and Noto Emoji load this way, so bold Persian is really bold.

`fonts.System(typeface)` loads the platform's own interface font, which is
a variable font too: SF Pro on iOS and macOS, Roboto on Android (or its
static files on older phones). Elsewhere it returns nothing. Put it first
so text looks as it does in the system's apps, with embedded fonts after
it for other scripts and platforms:

```go
look.Type.Sans = "System" // the system font first; Inter where there is none
th := theme.New(look, theme.WithFonts(fonts.Join(
	fonts.System("System"), inter.Collection(), vazirmatn.Collection(), notoemoji.Collection())...))
```

Gio's shaper tells faces apart by their parsed font, so each instance must
come from its own parse. `fonts.Instance` and `fonts.LoadVariable` do
that; `fonts.WithWeight` on a single parsed face is for one-off use.

## Gio's material widgets

`th.Material()` returns a `*material.Theme` kept in step with the look
(shaper, colours, text size, finger size). Use it for Gio's material
widgets next to uiext's own.
