# Motion, gestures and effects

## Motion

`ella.to/uiext/motion` is driven by the frame clock (`gtx.Now`). An
animation in progress asks for the next frame by itself, so there is no
ticker to run.

```go
// A value that glides to its target (a knob, a highlight, a width).
var x motion.Value
pos := x.Animate(gtx, target, motion.Quick)

// A one-shot transition (a screen fading in, a toast rising).
var in motion.Tween
in.Start(gtx.Now, motion.Fade)
p := in.Progress(gtx) // 0 → 1, eased; 1 once done
motion.Rise(gtx, p, 10, screen)
```

- **Durations:** `Quick` (180 ms), `Press`, `Fade`, `Sheet`, `Push`
  (360 ms), close to the phones' own.
- **Curves:** `EaseOut` (the default), `EaseOutQuint` (sheets), `EaseIn`,
  `EaseInOut`, `Spring`, `Linear`. Set `Value.Curve` or `Tween.Curve`.
- **Transforms:** `Squeeze` (pressed), `Scale`, `Opacity`, `Rise` (fade in
  while rising), `Grow` (fade in while growing), `Slide`, and `Breathe`
  (a slow pulse, for a recording dot).
- **Press feedback:** `motion.Pressed(gtx, &clickable)` is 1 while pressed
  and eases back to 0 after, so even a tap shorter than a frame shows. It
  needs no state beyond Gio's own.
- **Keyed state:** `motion.Store` keeps a `Value` per key. Every theme has
  one (`th.Anim`), and components key it by your widget state.
- **Reduced motion:** `motion.SetReduced(true)` makes every change instant
  and stops all extra frames, for the system's accessibility setting, for
  screenshots and for tests.

### Screen transitions

`motion.Layer` records part of the screen each frame and can freeze the
last frame as a snapshot. `motion.Transition` animates between that
snapshot and the live screen. The kinds are `PushIn`, `PopOut`,
`CrossFade`, `RiseIn`, `FallOut`, `ZoomIn` and `ZoomOut`, and slides
follow the reading direction. `nav.Stack` and `sheet.Sheet` are built on
them, and you can use them for any part of a screen that changes:

```go
var layer motion.Layer
var tr motion.Transition

// when the content changes:
tr = motion.Transition{Kind: motion.CrossFade, Start: gtx.Now, Duration: motion.Fade}
tr.Out, tr.HasOut = layer.Freeze()

// each frame:
in := layer.Record(gtx, func(gtx C) { content(gtx) })
tr.Layout(gtx, in)
layer.Commit()
```

## Gestures

`ella.to/uiext/gesturex`:

| | |
|---|---|
| `Swipe` | Follows a finger along an axis and springs back if let go short. `Update` reports true when a release goes through (past `Threshold` of the extent, or faster than `Fling`), and `Done` says where it was let go. `FollowText` flips horizontal swipes in right-to-left languages. Sheets and the stack use it |
| `LongPress` | Fires once when a `Clickable` is held (450 ms by default). `Fired()` lets you ignore the click that follows |
| `Hold` | A press held for a `Duration`, with `Progress` to show it (a destructive action, hidden developer settings) |
| `FocusArea` | A tap anywhere in a field's box focuses the editor and raises the keyboard. It needs no state. `kit.Input` uses it |
| `EditorEvents`, `LineEditor` | Read an editor's changes and Enter; set up a single-line, submitting, masked field |
| `KeepVisible` | Scroll a list so the child with the focused field stays above the keyboard |
| `BlockInput` | Swallow input over an area (a bar over a list, a screen that is moving) |
| `Keys`, `Back` | Keyboard shortcuts; Escape and Android's Back |
| `Confirm` | Tap again within 4 s to confirm ("Delete" becomes "Tap again to delete") |

## Effects

`ella.to/uiext/effect` draws attention to things that arrive:

```go
var fx effect.Store
fx.Start(msg.ID) // when a message arrives

// drawing it:
p := fx.Progress(gtx, msg.ID, 1200*time.Millisecond)
text := effect.Reveal(msg.Text, p, msg.ID, gtx.Now) // glyphs settle into the text
d := bubble.Draw(gtx, bubble.Text(text))
// Over the bubble's shape, pixelated, then sharp:
effect.Mosaic(gtx, draw.RRect(draw.Rect(d.Size), draw.Uniform(gtx.Dp(bubble.Radius))), bubble.Background, p, msg.ID)

effect.Appear(gtx, &fx, msg.ID, 280*time.Millisecond, row) // rise and fade in
```

`effect.Skeleton{Color, Sheen, Radius}.Layout(gtx, width, height)` draws
loading placeholders whose sheen sweeps across a column together.
