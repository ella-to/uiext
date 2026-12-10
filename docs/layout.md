# Layout

`ella.to/uiext/layoutx` extends `gioui.org/layout`. Use it next to
Gio's own layouts. Its types take *start* and *end* rather than left and
right, so one layout serves left-to-right and right-to-left languages (see
[Localisation](i18n.md#right-to-left)).

## Reading-direction layouts

| layoutx | Gio | Difference |
|---|---|---|
| `Flex`, `Row` | `layout.Flex` | Rows run from the reading start. A vertical flex's `Start` and `End` alignments follow the reading direction. Cross alignment works in a box of fixed height (Gio hands the minimum to rigid children, so labels in a fixed-height bar sit at its top) |
| `Inset{Top, Bottom, Start, End}` | `layout.Inset` | Start and end; `UniformInset(v)`, `Symmetric(v, h)` |
| `TopStart`, `Top`, `TopEnd`, `Start`, `Center`, `End`, `BottomStart`, `Bottom`, `BottomEnd` | `layout.NW` … | Resolve to the mirrored direction in right-to-left |
| `Stack{Alignment}` | `layout.Stack` | A reading-direction alignment |

`Mirror(gtx, x, w, boxWidth)` mirrors a position you draw by hand.

## Everyday layouts

```go
layoutx.VStack(gtx, 12, a, b, c)        // full width, 12 dp apart
layoutx.HStack(gtx, 8, icon, label)     // a row from the start, centred vertically
layoutx.Column(gtx, a, b)               // natural widths, from the start
layoutx.Stretch(gtx, a, b)              // full widths
layoutx.Centered(gtx, art, title, body) // each centred
layoutx.MaxWidth(gtx, 560, w)           // a readable column, centred on wide windows
layoutx.Wrap{Gap: 8, RowGap: 8}.Layout(gtx, chips...) // rows that wrap; MaxRows; Align
layoutx.Grid(gtx, 4, 10, tiles...)      // equal columns
layoutx.Square(gtx, 44, w)              // an exact square
layoutx.MinHeightCenter(gtx, 52, w)     // vertically centred in at least 52 dp
```

Small helpers: `Gap`, `HGap` and `VGap` (spacers), `Nothing`, `If(cond,
w)` for optional children, `Natural(w)` (clear the minimum width) and
`FullWidth(w)`.

## Size classes

```go
switch layoutx.DefaultBreakpoints.ClassOf(gtx) {
case layoutx.Compact:  // phones: one pane
case layoutx.Medium:   // small tablets: a rail, two panes
case layoutx.Expanded: // big tablets, desktops: a sidebar, more panes
}

layoutx.Adaptive{Compact: phone, Medium: tablet, Expanded: desktop}.Layout(gtx)
```

The default breakpoints are 600 dp and 840 dp (Material's window size
classes). Pass your own, such as `Breakpoints{Medium: 700, Expanded: 1100}`.

## The safe area and the keyboard

```go
safe := layoutx.SafeArea{Top: e.Insets.Top, Bottom: e.Insets.Bottom, Left: e.Insets.Left, Right: e.Insets.Right}

var kb layoutx.Keyboard
safe = kb.Update(gtx, safe) // each frame
if kb.Up { ... }            // the soft keyboard is up
```

Android reports the keyboard as the bottom inset, while iOS shrinks the
window instead. `Keyboard` detects both and drops the home indicator's
inset when the window already sits above the keyboard.

`layoutx.CenteredScroll` lays a form out in the middle of the screen
(a login, an empty state). When the form doesn't fit, for example with
the keyboard up or large text, it scrolls. Once each time the keyboard
comes up, it scrolls to the end so the fields and the button are above
it:

```go
var form layoutx.CenteredScroll
form.MaxWidth, form.Inset = 420, layoutx.Symmetric(28, 22)
form.Layout(gtx, kb.Up && fieldFocused, formWidget)
```

`layoutx.InsetsWait` holds drawing back for a moment on phones whose
first frames come before the system bars' sizes are known, so the screen
doesn't jump.
