# Navigation, sheets and toasts

## Scaffold: tab bar, rail, sidebar

| Phone | Tablet | Desktop |
|---|---|---|
| ![](images/app-aurora-dark.png) | ![](images/app-tablet.png) | ![](images/app-desktop.png) |

`nav.Tabs` is the state of the app's top-level destinations. A
`nav.Scaffold` draws them in the form the window calls for: a tab bar
under 600 dp, a rail from 600 dp, and a sidebar from 840 dp (see
`layoutx.Breakpoints`). The choice survives resizes and rotations.

```go
tabs := &nav.Tabs{Items: []nav.Item{
	{Icon: icon.Clock, Label: "Codes", Badge: 3},
	{Icon: icon.Vault, Label: "Secrets"},
	{Icon: icon.Settings, Label: "Settings", Dot: true},
}, Action: &add} // optional: a centre "+" button
sc := nav.Scaffold{Tabs: tabs, ActionIcon: icon.Plus, Brand: logo.Layout}

// each frame:
if tabs.Update(gtx) { ... } // the selection changed
if tabs.Reselected() { ... } // the selected tab tapped again: back to its top
sc.Layout(gtx, th, safe, func(gtx C, in layoutx.SafeArea) D {
	// in: the safe area left for content, the tab bar included on phones
	return screens[tabs.Selected](gtx, in)
})
```

- `Item.Badge` shows a count, and `Item.Dot` a dot.
- `Tabs.ActionDisabled` dims the action and keeps it from taps, in every
  form (adding is not possible right now).
- `Scaffold.SidebarAction` replaces the sidebar's action with a
  full-width button. `SidebarExtra` adds sections such as folders (draw
  their entries with `SidebarStyle.NavItem`), and `SidebarFooter` adds
  something at the bottom, such as a plan meter.
- `Scaffold.HideTabBar` hides the tab bar, for a pushed screen on a phone.
- `nav.TabBar`, `nav.Rail` and `nav.Sidebar` can also be used on their
  own.

## Stack: push, pop, swipe back

```go
var stack nav.Stack
stack.SwipeBack = true
stack.Reset(nav.PageFunc(listScreen))

stack.Push(nav.PageFunc(detailScreen)) // slides in from the trailing edge
stack.Pop()                            // slides back out
stack.Replace(page)                    // cross-fades
stack.Layout(gtx)                      // each frame, filling the constraints

if gesturex.Back(gtx) && stack.CanPop() { stack.Pop() } // Escape, Android's Back
```

Screens move as they do on phones. The new screen slides over the old
one, which moves a little and dims, and the moving edge casts a shadow.
Each frame of the top page is recorded so the outgoing screen can animate
as a snapshot while the new one is drawn live. With `SwipeBack`, a finger
at the leading edge (the left, or the right in right-to-left languages)
drags the top screen away. Let go past a third of the width, or with a
flick, and it pops from where it was. Short of that, it springs back.
`EdgeTop` and `EdgeBottom` keep the swipe off bars, and nothing takes taps
while a transition runs.

`nav.Split{}.Layout(gtx, list, detail)` lays a list and a detail pane side
by side for wider windows.

## Bars

```go
bar := nav.Bar(th, "Settings")
bar.Back = &back            // a back button; BackLabel for "‹ Back"
bar.Actions = []layout.Widget{share.Layout}
bar.Centered = true         // iOS; leading otherwise
bar.SafeTop = safe.Top
bar.Background, bar.Divider = th.Palette.Background, true
bar.Tint = th.Palette.Text  // Back's colour; the accent by default
```

### Large title

| At rest | Scrolled |
|---|---|
| ![](images/largetitle-rest.png) | ![](images/largetitle-scrolled.png) |

Scrolling screens can use iOS's large title. A large serif title sits
in the page and shrinks and fades as the page scrolls under a frosted bar,
where the title comes back small.

```go
lt := nav.LargeTitle{Title: "Settings", SafeTop: safe.Top, Back: &back}
first := 0 // the title's height, from the last frame
scrolled := nav.Scrolled(&list, first)
list.Layout(gtx, n+1, func(gtx C, i int) D {
	if i == 0 {
		d := lt.TitleWidget(th, scrolled)(gtx)
		first = d.Size.Y
		return d
	}
	return rows[i-1](gtx)
})
lt.Bar(gtx, th, scrolled) // over the list
```

## Sheets

| Bottom | Card | Dialog |
|---|---|---|
| ![](images/app-sheet.png) | ![](images/app-card-sheet.png) | ![](images/sheet-dialog.png) |

```go
var s sheet.Sheet
s.Title = th.T("New contact")
s.Presentation = sheet.Auto // Bottom on phones, Dialog on wider windows
s.Open(gtx.Now)

// each frame, after the screen:
s.Behind(gtx, safe, screen) // in place of screen(gtx): a Card sheet pushes it back
s.Layout(gtx, th, safe,
	func(gtx C) D { s.NoteFocus(gtx, &name); return kit.Field(th, &name, "Name", "").Layout(gtx) },
	layoutx.VGap(16),
	save.Layout,
)
if s.Closed() { forgetDraft() } // the user closed it (scrim, ×, drag, Back)
if saved { s.Close(gtx.Now) }
```

| Presentation | |
|---|---|
| `Bottom` | Rises from the bottom, as tall as its content (up to 92%), with a grab handle. Drag it down to dismiss (see below) |
| `Card` | A page sheet: stops below the status bar. With `CardShrink` (iOS), the screen behind shrinks into a card; with `CardDim` (Material), it stays and dims. Drag it down to dismiss (see below) |
| `Full` | A page rising over the whole window |
| `Dialog` | A centred panel growing in over the scrim |
| `Auto` | `Bottom` when compact, `Dialog` otherwise |

A `Bottom` or `Card` sheet without detents follows a finger on its top
one to one. Let go past a quarter of its height, it closes from there;
short of it, it springs back to its place, however fast the finger moved.
The drag takes the finger only once it has moved 8 dp down, so a tap on
the close button, even a wobbly one, stays a tap.

- `Header`: `HeaderLeading` (Material), `HeaderCentered` (iOS: a centred
  title and a small round close button), or `HeaderNone`.
- `Pinned` stays between the header and the rows, which scroll under it
  (tabs, a search field).
- `Persistent` sheets ignore the scrim, drags and Back, and close only
  with `Close`.
- Rows scroll when they don't fit. Set `Keyboard` from
  `layoutx.Keyboard.Up`, and the row holding the focused field (reported
  with `NoteFocus`) stays above the keyboard.
- Closing animates from wherever the sheet is, including a drag that was
  let go halfway. The sheet falls away as it last looked, so you can
  stop laying out its rows once it is closed.
- `Background` is the panel's colour (the palette's `Surface` when zero).

### Pages

A sheet can open pages of its own, as Settings opens one of its screens.
Change the rows, and tell the sheet so it slides the new page in over the
old one (on a dialog, the pages cross-fade). While a page has one to go
back to, set `Nested`. Back, the close button and a tap outside then go
back, and `WentBack` reports it. A drag down still closes the sheet.

```go
if openActivity.Clicked(gtx) {
	page = activity
	s.Push(gtx.Now)
}
s.Nested = page == activity
if s.WentBack() {
	page = settings
	s.Pop(gtx.Now)
}
s.Title = th.T(titleOf(page))
s.Layout(gtx, th, safe, rowsOf(page)...)
```

While the pages slide, the sheet takes no taps.

### Detents, frozen and modeless sheets

![A modeless sheet resting at half height](images/app-detents.png)

A bottom sheet can rest at several heights, as maps and music players do:

```go
s.Presentation = sheet.Bottom
s.Detents = sheet.PeekHalfFull      // or []sheet.Detent{0.3, sheet.DetentFit, 1}
s.InitialDetent = 1                 // opens at half
s.Modeless = true                   // no scrim: the screen around it stays usable
s.Open(gtx.Now)

s.SetDetent(2)                      // spring to full
i := s.Detent()                     // where it rests
s.Freeze()                          // hold it where it is
s.Unfreeze()
```

- **Detents** are shares of the height sheets may take (`0.5` is half,
  `1` is as tall as sheets go), or `DetentFit` for the content's own
  height, lowest first. The top of the sheet drags it. A slow release
  settles on the nearest detent, and a flick moves one detent its way.
  The settling is a spring that carries the finger's speed. Pulled below
  half the lowest detent, or flicked down from it, the sheet closes,
  unless it is `Persistent`. Its rows scroll within whatever height it
  has.
- **Frozen** (`Freeze`, `Unfreeze`, or the `Frozen` field) holds any sheet
  where it is: it cannot be dragged, and the scrim, the close button and
  Back do not close it. Its content stays usable, for a form while it
  saves or a step that must be finished. The grab handle and the close
  button hide while it is frozen.
- **Modeless** sheets draw no scrim and let taps and scrolls outside them
  reach the screen.

## Toasts

```go
var toasts toast.Toaster
toasts.Show(gtx.Now, th.T("Copied"), toast.Success)
toasts.Push(gtx.Now, toast.Message{Text: th.T("Deleted"), Action: "Undo"})
if toasts.Action() { undo() }
toasts.Layout(gtx, th, safe.Bottom+tabBarHeight) // last, over everything
```

Toasts queue, rise into place, and fade by themselves. The kinds are
`Info`, `Success`, `Warning` and `Error`, each with its icon. `Replace`
drops the queue, and `Dismiss` hides the current toast early.
