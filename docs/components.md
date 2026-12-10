# Components

Everything in `ella.to/uiext/kit`. Each section shows the components in
the four built-in looks (Aurora dark and light, Paper light and dark).
Constructors take the theme first and Gio's widget state second, and
return a style whose fields you may change before `Layout`. Labels passed
to constructors are translated (see
[Getting started](getting-started.md#the-convention)).

- [Buttons](#buttons)
- [Fields](#fields)
- [Toggles](#toggles)
- [Identity](#identity)
- [Progress](#progress)
- [Lists and surfaces](#lists-and-surfaces)
- [Feedback](#feedback)
- [Chat](#chat)

---

## Buttons

![Buttons](images/kit-buttons.png)

```go
kit.Button(th, &c, "Save changes")                 // the primary button
kit.KindButton(th, &c, kit.Secondary, "Cancel")    // any kind
kit.IconButton(th, &c, icon.Settings)              // plain, round, 40 dp
kit.KindIconButton(th, &c, kit.Accent, icon.Plus)  // filled: a floating action button
kit.Link(th, &c, "Forgot password?")               // text that acts
```

**Kinds** (`kit.Kind`): `Primary` (the palette's primary fill or
gradient), `Secondary` (a soft fill), `Outline`, `Plain` (no fill until
hovered), `Danger`, `DangerOutline`, `Accent`, `Success`, `Elevated` (a
card with a soft shadow), `TextOnly`. `SetKind` changes the kind of a
style after the constructor.

**ButtonStyle fields**

| Field | |
|---|---|
| `Label`, `Icon`, `IconAfter` | The content; `IconAfter` puts the icon after the label ("Next →") |
| `Size` | `kit.Regular`, `kit.Small`, `kit.Large` |
| `FullWidth`, `Disabled`, `Loading` | `Loading` shows a spinner and disables |
| `Background`, `Gradient`, `Foreground`, `BorderColor` | Prefilled from the kind; override freely |
| `Radius`, `Height`, `Padding`, `TextStyle` | Prefilled from the look |
| `Press`, `Shadow`, `ShadowColor` | Prefilled from the look's feel: dim, squeeze or sink; Paper's offset block |

Buttons show a focus ring when focused from the keyboard.
`IconButtonStyle` has `Size`, `IconSize`, `Round`, the same colours, and
`Press` and `Shadow`.

## Fields

![Fields](images/kit-fields.png)

```go
kit.Field(th, &ed, "Email", "you@example.com") // label, box, help or error
kit.Input(th, &ed, "Search")                   // just the box
kit.TextArea(th, &ed, "Notes", 3)              // multi-line, 3 lines tall
```

A tap anywhere in the box focuses the editor and raises the soft keyboard,
not only a tap on its line of text. The outline lights up in the accent
colour when focused and in the danger colour on error.

| InputStyle field | |
|---|---|
| `Hint`, `Mono` | Placeholder; monospace text for codes and keys |
| `Leading`, `Trailing` | Widgets inside the box: a search icon, a clear or reveal button |
| `Pill`, `MinHeight`, `Radius`, `Inset` | Shape |
| `Error` | The danger outline |
| `OwnDirection` | Lay the text out in its own direction |
| colours, `TextStyle` | From the look |

`FieldStyle` adds `Label`, `Help` and `Error` (the error replaces the help
and marks the box). Set an editor up with `gesturex.LineEditor(&ed,
key.HintEmail, false)` (single line, submit on Enter, a keyboard hint,
and an optional mask for passwords), and read it with
`gesturex.EditorEvents(gtx, &ed)`.

## Toggles

![Toggles](images/kit-toggles.png)

```go
kit.Switch(th, &b)                                  // b: widget.Bool
kit.ToggleRow(th, &b, "Notifications", "A banner for each new message")
kit.Check(th, &b, "Remember me")                    // round; Square for a box
kit.Radio(th, &e, "small", "Small")                 // e: widget.Enum
kit.Segmented(th, &e,
	kit.Segment{Key: "system", Label: "System"},
	kit.Segment{Key: "dark", Label: "Dark", Icon: icon.Moon},
)
kit.Chip(th, &c, "Codes", selected)
kit.Slider(th, &f)                                  // f: widget.Float, 0 to 1
```

- The switch's knob slides and its track fades. The segmented control's
  highlight slides to the chosen segment. Their motion is kept in
  `th.Anim`, keyed by your widget state, so you keep no extra state.
- A toggle row is one tap target, the whole row.
- `Segmented` sets the enum to the first key when it is empty.
- `SwitchStyle.Draw(gtx, on)` and `CheckStyle.Draw(gtx, on)` draw the
  control without taking taps, for rows that handle the tap themselves.
  A switch drawn for a value you keep elsewhere has no `widget.Bool` to
  key its motion by. Set `Key` to something of yours (its row's
  clickable).
- For a value kept elsewhere (a setting, a server's state),
  `kit.ToggleRowFor(th, &click, on, title, hint)` shows `on` and reports
  taps through `click`. Flip the value yourself:

  ```go
  if s.notify.Clicked(gtx) {
  	settings.Notify = !settings.Notify
  }
  kit.ToggleRowFor(th, &s.notify, settings.Notify, "Notifications", "").Layout(gtx)
  ```

  `kit.SegmentedFor(th, clicks, selected, segments...)` does the same for
  a segmented control: it shows segment `selected`, and `clicks[i]`
  reports a tap on segment `i`.
- Lay chips out with `layoutx.Wrap{Gap: 8}.Layout(gtx, chips...)`.

## Identity

![Identity](images/kit-identity.png)

```go
a := kit.Avatar(th, "Ada Lovelace", contactID) // initials on a gradient from the seed
a.Online = true                                // a presence dot
a.Square = true                                // groups and channels
a.Icon = icon.Megaphone                        // instead of initials
a.Image = &photo                               // a paint.ImageOp, cropped to fill
kit.Count(th, unread)                          // "3", "99+"; nothing for 0
kit.Tag(th, "admin", th.Palette.Info)          // a label on a soft tone
kit.Tile(th, icon.Key, th.Palette.ToneFor(folder))
kit.Logo(th, icon.Shield)                      // a glowing gradient tile
```

`kit.Initials` makes the initials, and `kit.Dot` draws a status dot.

## Progress

![Progress](images/kit-progress.png)

```go
kit.Spinner(th)
kit.Ring(th, 0.4)                    // a circular progress, optional Label
kit.Countdown(th, secondsLeft, 30)   // a 2FA code's ring: green, amber, red
kit.Meter(th, used/limit)            // a bar; LayoutKey(gtx, key) glides to new values
kit.LevelBars(th, levels)            // a microphone's recent levels
```

## Lists and surfaces

![Lists](images/kit-lists.png)

```go
row := kit.ListRow(th, &c, "Ada Lovelace", "The engine runs!") // content: not translated
row.Leading = kit.Avatar(th, "Ada Lovelace", id).Layout
row.Meta = th.Language.Stamp(sent, now)
row.Trailing = kit.Count(th, 2).Layout

kit.NavRow(th, &c, icon.Palette, th.Palette.Accent, "Appearance", "Dark, light or as the system")
kit.Group(th).Layout(gtx, row1.Layout, row2.Layout) // rows on a card, with dividers
kit.Section(th, "Profile").Layout                   // the heading above a group
kit.Card(th).Padded(16).Layout(gtx, w)               // a card as the look draws them
kit.Surface(th, color).Layout(gtx, w)               // any rounded panel
kit.Divider(th).Layout
kit.ActionTile(th, &c, icon.Copy, "Copy")           // icon over label; Danger for red
```

`ListRowStyle` also has `TitleWidget` and `SubtitleWidget` to replace the
text, `Chevron`, `Selected` (for the open item beside a list), `MaxLines`
for the subtitle, and colours. `SurfaceStyle` has a background or
gradient, radius or per-corner radii, a border and a `draw.Shadow`.
`SectionStyle.Trailing` puts a widget at the end of the heading, such as
a "See all" link.

## Feedback

![Feedback](images/kit-feedback.png)

```go
kit.ErrorBanner(th, err)                    // nothing when the text is empty
b := kit.Banner(th, th.Palette.Info, "You are offline.")
b.Icon, b.Title, b.Action = icon.WiFiOff, "Offline", retry.Layout
e := kit.Empty(th, icon.Vault, "No secrets yet", "Add a password, a key or a 2FA code.")
e.Action = addButton.Layout
```

See also [toasts](navigation.md#toasts).

## Chat

![Chat](images/kit-chat.png)

```go
b := kit.Bubble(th, outgoing)
b.Tail = lastOfRun                        // the sharper corner toward the sender
b.Layout(gtx, b.Text(message))            // the text in its own direction
b.Layout(gtx, func(gtx C) D {             // anything inside
	return layoutx.Column(gtx,
		kit.Quote(th, author, quoted).OnFill(b.Foreground).Layout,
		b.Text(message),
	)
})
kit.DaySeparator(th, th.Language.DayLabel(day, now))
c := kit.Composer(th, &ed, &send, "Message")
c.Start = attachButton.Layout
c.Idle = micButton.Layout                 // shown instead of send while empty
```

Pair bubbles with `effect.Appear` to make new messages rise in, and with
`effect.Reveal` and `effect.Mosaic` for a "decrypting" arrival
([Animation](animation.md#effects)).

## Text helpers

`kit.EmojiSpaces(s)` narrows the space after an emoji (an emoji font's
space is as wide as an emoji). `kit.IsEmoji(r)` tells whether a rune is
part of an emoji. List rows and bubbles apply `EmojiSpaces` for you.
