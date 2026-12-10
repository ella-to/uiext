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
sc.Layout(gtx, th, safe, func(gtx C, in layoutx.SafeArea) D {
	// in: the safe area left for content, the tab bar included on phones
	return screens[tabs.Selected](gtx, in)
})
```

- `Item.Badge` shows a count, and `Item.Dot` a dot.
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
| `Bottom` | Rises from the bottom, as tall as its content (up to 92%), with a grab handle. Drag it down to dismiss |
| `Card` | iOS page sheet: stops below the status bar, and the screen behind shrinks into a card. Drag it down to dismiss |
| `Full` | A page rising over the whole window |
| `Dialog` | A centred panel growing in over the scrim |
| `Auto` | `Bottom` when compact, `Dialog` otherwise |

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
  let go halfway.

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
