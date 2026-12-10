# uiext

A UI toolkit for [Gio](https://gioui.org): themeable, localisable and
composable components for phone, tablet, desktop and web apps written in Go.

uiext gathers what Gio apps end up writing again and again: a complete
component set, right-to-left support, screen transitions, press
feedback, collapsing titles, vector icons, and two complete looks, one
of them a printed "paper" look. Everything is general, so the next app
gets it for free.

| Aurora (dark) | Paper (light) | Persian, right to left | A bottom sheet |
|---|---|---|---|
| ![](docs/images/app-aurora-dark.png) | ![](docs/images/app-paper-light.png) | ![](docs/images/app-rtl.png) | ![](docs/images/app-sheet.png) |

![The same components in the four built-in looks](docs/images/kit-buttons.png)

## Why

Gio gives you fast, portable immediate-mode drawing and very little else.
Every app ends up writing the same things: a button that feels pressed, a
text field you can tap anywhere, a switch that slides, a sheet you can drag
down, a tab bar that becomes a sidebar on a tablet, translations, and a
layout that mirrors for Arabic and Persian. uiext is those things, written
once, with one theme driving all of them.

- **Themeable.** A `theme.Look` names colours by role (background, card,
  primary, accent, success…), text by role (display, title, body,
  caption…), corner radii, and a *feel*: how controls answer a press
  (dim, squeeze, sink), what shadows buttons cast, how tall controls are.
  Four looks ship ready to use, and you can change any field of them.
- **Localisable.** JSON catalogues keyed by the English text, plurals,
  native digits, localised dates. Right-to-left languages mirror the whole
  interface: rows, insets, icons that point, switches, sliders, swipes,
  screen transitions. You don't need a fork of Gio.
- **Composable.** Components follow Gio's own convention: a constructor
  takes the theme and Gio's widget state (`widget.Clickable`, `Bool`,
  `Enum`, `Editor`) and returns a style struct whose fields you can change
  before calling `Layout`. Nothing owns your state, and nothing hides
  Gio from you.

## Install

```sh
go get ella.to/uiext
```

uiext targets Gio v0.10.3 and Go 1.27.

## A first screen

```go
th := theme.New(theme.PaperLight(), theme.WithFonts(
	fonts.Join(inter.Collection(), instrumentserif.Collection(), jetbrainsmono.Collection())...))

// each frame:
gtx = th.Frame(gtx) // the theme's language and reading direction
save := kit.Button(th, &s.save, "Save")
save.Icon, save.FullWidth = icon.Check, true
layoutx.VStack(gtx, 16,
	th.Label(th.Type.Display, "Profile").Layout,
	kit.Field(th, &s.name, "Name", "Ada Lovelace").Layout,
	save.Layout,
)
if s.save.Clicked(gtx) { ... }
```

[examples/minimal](examples/minimal/main.go) is this as a complete
program. [examples/gallery](examples/gallery) shows everything: run it
with `go run ./examples/gallery`, resize the window to watch the tab bar
turn into a rail and then a sidebar, and switch to Persian in Settings.

## Packages

| Package | What it is |
|---|---|
| [`theme`](theme) | `Theme`, `Look` (`Palette`, `Typography`, `Shape`, `Feel`), the Aurora and Paper looks, light/dark/system appearance |
| [`kit`](kit) | The components: buttons, icon buttons, links, fields, text areas, switches, toggle rows, checks, radios, segmented controls, chips, sliders, cards, groups, sections, list rows, avatars, counts, tags, tiles, spinners, meters, rings, level bars, banners, empty states, action tiles, chat bubbles, quotes, composers |
| [`nav`](nav) | Navigation stack with push/pop and swipe back, top bars, a large title that collapses into a frosted bar, tab bar, rail, sidebar, an adaptive `Scaffold`, split panes |
| [`sheet`](sheet) | Sheets: bottom sheets with detents (peek, half, full) that can be frozen in place or left modeless, iOS card sheets, full pages, dialogs; drag to dismiss |
| [`toast`](toast) | Transient messages with kinds and an action |
| [`icon`](icon) | 87 vector icons drawn from SVG markup, your own SVG icons, Material (IconVG) icons, platform symbols (SF Symbols) |
| [`i18n`](i18n) | Languages from JSON catalogues, plurals, digits, dates, text direction |
| [`layoutx`](layoutx) | Reading-direction layouts (`Row`, `Inset`, `Direction`), stacks, `Wrap`, `Grid`, `MaxWidth`, size classes, safe area, soft keyboard detection |
| [`animation`](animation) | Curves, tweens, springs with fling velocity, timed animations with delay, repeat and reverse, keyframes, stagger, colour and point glides, press feedback, transforms (squeeze, rise, grow, shake), screen transitions, view switchers, reduced motion |
| [`gesturex`](gesturex) | Swipes with velocity, long press, hold, tap-to-focus fields, key helpers, tap-again confirmation |
| [`effect`](effect) | Decrypt scramble, mosaic, arrival rise, loading skeletons |
| [`qr`](qr) | QR codes: encode and draw, with rounded modules and a centre mark |
| [`draw`](draw) | Colours, rounded shapes kept across frames, gradients, outlines, arcs, layered shadows, scrims |
| [`fonts`](fonts) | Embeddable font families: Inter, Instrument Serif, JetBrains Mono, Noto Emoji, Vazirmatn |

## Documentation

- [Getting started](docs/getting-started.md): the frame loop, the conventions, a first app
- [Theming](docs/theming.md): looks, palettes, type, shape, feel, fonts, your own look
- [Localisation and right to left](docs/i18n.md)
- [Components](docs/components.md): every `kit` component, with pictures
- [Navigation, sheets and toasts](docs/navigation.md)
- [Layout](docs/layout.md): `layoutx`, size classes, the keyboard
- [Icons](docs/icons.md)
- [Animation, gestures and effects](docs/animation.md)
- [Drawing fast](docs/performance.md): what makes a frame slow in Gio, and how uiext avoids it

Every package has Go documentation (`go doc ella.to/uiext/kit`).

## Screenshots and tests

`go test ./...` runs the unit and interaction tests (taps, drags and
swipes go through Gio's real input router). The screenshots in `docs/`
come from `internal/shot`, which renders with Gio's headless GPU:

```sh
UIEXT_DOCS=1 go test ./internal/shot -run TestDocs   # regenerate docs/images
SHOT_DIR=/tmp/shots go test ./internal/shot          # every component, every look, LTR and RTL
```

## Licence

uiext is under the [MIT licence](LICENSE).

The fonts under `fonts/` are under the SIL Open Font License; see the
`OFL.txt` beside each. Import only the families you use: each is its own
package, so the others are not embedded in your binary.
