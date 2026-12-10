# Getting started

This guide builds [examples/minimal](../examples/minimal/main.go): a themed
screen with a field, a switch and a button that shows a toast. Run it with:

```sh
go run ./examples/minimal
```

## The frame loop

A uiext app is a Gio app. You keep a `*theme.Theme` for the life of the
window and lay the interface out on every `app.FrameEvent`:

```go
th := theme.New(theme.PaperLight(), theme.WithFonts(
	fonts.Join(inter.Collection(), instrumentserif.Collection(), jetbrainsmono.Collection())...))

var ops op.Ops
for {
	switch e := w.Event().(type) {
	case app.DestroyEvent:
		return e.Err
	case app.FrameEvent:
		gtx := th.Frame(app.NewContext(&ops, e))
		safe := layoutx.SafeArea{Top: e.Insets.Top, Bottom: e.Insets.Bottom}
		s.layout(gtx, th, safe)
		e.Frame(gtx.Ops)
	}
}
```

Three things matter here:

- `theme.New(look, options…)` makes the theme. The look is how things look
  (see [Theming](theming.md)), and the options give it fonts and a
  language.
- `th.Frame(gtx)` sets `gtx.Locale` to the theme's language, so the
  layout and text shaping know the reading direction. Call it once at the
  top of every frame.
- `layoutx.SafeArea` carries the system's insets: the status bar, the home
  indicator, the soft keyboard. Screens, sheets, tab bars and toasts take
  it so that nothing ends up under the system's bars.

## The convention

Every component works the way Gio's own `material` package does:

1. **Your state, Gio's types.** Keep `widget.Clickable`, `widget.Bool`,
   `widget.Enum`, `widget.Editor` and `widget.Float` in your own structs,
   exactly as you would with plain Gio.
2. **A constructor returns a style.** `kit.Button(th, &s.save, "Save")`
   returns a `kit.ButtonStyle` filled in from the theme's look.
3. **Change any field, then lay it out.**

```go
save := kit.Button(th, &s.save, "Save")
save.Icon = icon.Check   // an icon before the label
save.FullWidth = true    // as wide as the column
save.Layout(gtx)

if s.save.Clicked(gtx) { // handle it as with any Gio clickable
	...
}
```

Styles are plain values: copy them, keep a customised one in a variable,
or wrap a constructor in a function of your own to build an app-specific
component.

```go
// dangerButton is how this app draws destructive actions.
func dangerButton(th *theme.Theme, c *widget.Clickable, label string) kit.ButtonStyle {
	b := kit.KindButton(th, c, kit.DangerOutline, label)
	b.Icon = icon.Trash
	return b
}
```

### Interface text is translated, content is not

Text that you pass to a constructor is interface text, so it goes through
the theme's language: `kit.Button(th, c, "Save")` shows "ذخیره" when the
theme's language is Persian. Text that is content, such as a person's name
or a message, must not be translated. Constructors that take content say
so in their docs (`kit.ListRow`, `kit.Bubble`, `kit.Quote`). For anything
else, assign the field after the constructor:

```go
row := kit.ListRow(th, &c, contact.Name, contact.Status) // content: as is
b := kit.Button(th, &c, "")
b.Label = contact.Name // raw, not translated
```

For text drawn on its own, `th.Label(style, s)` translates and
`th.Text(style, s)` does not.

## Laying screens out

`layoutx` has the small layouts you reach for constantly. Use them instead
of `layout.Flex` and `layout.Inset`, because they follow the reading
direction:

```go
layoutx.VStack(gtx, 16, a, b, c)            // full-width column, 16 dp apart
layoutx.HStack(gtx, 8, icon, label)         // a row from the reading start
layoutx.Inset{Start: 20, End: 20}.Layout(gtx, w)
layoutx.MaxWidth(gtx, 480, w)               // a readable column on wide windows
layoutx.Wrap{Gap: 8}.Layout(gtx, chips...)  // rows that wrap, like words
```

See [Layout](layout.md) for everything else, including size classes and
the soft keyboard.

## A whole app

Bigger apps usually want:

- `nav.Scaffold` for top-level destinations: a tab bar on phones, a rail on
  small tablets, a sidebar on big tablets and desktops.
- `nav.Stack` to push and pop screens, with swipe back.
- `sheet.Sheet` for modal tasks, and `toast.Toaster` for confirmations.

[examples/gallery](../examples/gallery/gallery/gallery.go) puts all of
them together. Read it next, then the [component reference](components.md).
