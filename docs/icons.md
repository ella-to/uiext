# Icons

![The built-in icons](images/icons.png)

`ella.to/uiext/icon` draws icons as vectors, so they are sharp at any size
and take any colour. Every icon is an `icon.Icon`:

```go
type Icon interface {
	Layout(gtx layout.Context, size unit.Dp, c color.NRGBA) layout.Dimensions
}

icon.Search.Layout(gtx, 22, th.Palette.Muted)
icon.Widget(icon.Search, 22, c) // as a layout.Widget
```

Components take an `icon.Icon` wherever they show one (`ButtonStyle.Icon`,
`kit.Tile`, `nav.Item`), so built-in icons, your own and Material's can
be mixed freely.

## The built-in set

87 outline icons on a 24-unit square with 2-unit round strokes, all
drawn in the same hand:

- **Navigation:** `Back`, `Forward`, `Up`, `Down`, `ArrowBack`,
  `ArrowNext`, `ArrowUp`, `Close`, `Menu`, `More`, `Home`, `External`
- **Actions:** `Plus`, `Minus`, `Check`, `Checks`, `Search`, `Copy`,
  `Paste`, `Edit`, `Trash`, `Share`, `Move`, `Refresh`, `Download`,
  `Upload`, `Send`, `Reply`, `Attach`, `Link`, `Filter`, `Logout`
- **Status:** `Info`, `Alert`, `Warning`, `CheckCircle`, `Clock`,
  `Timer`, `Bell`, `Star`, `Heart`, `Spark`, `Bolt`, `Activity`, `Chart`
- **Security:** `Lock`, `Unlock`, `Vault`, `Key`, `Shield`,
  `Fingerprint`, `FaceID`, `Eye`, `EyeOff`, `QR`
- **People:** `User`, `UserPlus`, `Users`, `Chat`, `Mail`, `Phone`,
  `Megaphone`, `Globe`
- **Media:** `Camera`, `Image`, `Mic`, `Play`, `Pause`, `File`, `Folder`
- **Devices and places:** `Settings`, `Devices`, `Server`, `Storage`,
  `Keyboard`, `WiFi`, `WiFiOff`, `Bluetooth`, `Cloud`, `Card`,
  `Package`, `Route`, `Pin`, `Calendar`, `Sun`, `Moon`, `Palette`,
  `Language`

`icon.Builtin` is the set by name (`icon.Builtin.Get("search",
icon.Info)`), for icons chosen by data.

Icons that point along the line of text (`Back`, `Forward`, `ArrowBack`,
`ArrowNext`, `Send`, `Reply`, `Logout`) mirror in right-to-left
languages.

## Your own icons

Write icons as the SVG elements inside an `<svg viewBox="0 0 24 24">`:

```go
var Rocket = icon.MustParse("rocket",
	`<path d="M5 19c1-4 4-9 9-12 3-2 5-2 5-2s0 2-2 5c-3 5-8 8-12 9z"/><circle cx="14.5" cy="9.5" r="1.5"/>`,
	icon.Symbol("airplane"), // the SF Symbol to prefer on iOS (optional)
)
```

- Supported elements are `path` (every command: M L H V C S Q T A Z,
  absolute and relative, including compact arc flags such as `a1 1 0
  011 1`), `circle`, `ellipse`, `rect` (with `rx`), `line`, `polyline`
  and `polygon`.
- Shapes are stroked, with round caps. A shape with `fill="currentColor"`
  (or any fill other than `none`) is filled. `stroke-width` sets a
  shape's own width.
- The options are `icon.ViewBox(side)` for markup drawn on another
  square, `icon.StrokeWidth(w)`, `icon.Mirrored()` and
  `icon.Symbol(name)`.

Most outline icon sets (Lucide, Feather, Tabler) can be pasted in as they
are.

## Material icons

```go
import "golang.org/x/exp/shiny/materialdesign/icons"

var Star = icon.FromIconVG(icons.ToggleStar)
```

`icon.Material` wraps a `*widget.Icon`, with the same `Mirror` and
`Symbol` options.

## Platform symbols

On iOS, icons can be drawn with SF Symbols so they look like the system's
own. Implement `icon.Symbols` in your iOS host: draw the named symbol into
a coverage mask of px × px bytes. Then install it:

```go
icon.SetSymbols(iosSymbols{})
```

Icons that name a symbol use it when the provider has it, and fall back
to their vector drawing when it doesn't. Masks are cached by name and
size, and tinted images by colour. Every built-in icon names its SF
Symbol.

## Drawing functions

`icon.Func` adapts any drawing function, given the size in pixels, to an
`Icon`, for marks that aren't worth SVG.
