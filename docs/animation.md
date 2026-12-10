# Animation, gestures and effects

## Animation

`ella.to/uiext/animation` is driven by the frame clock (`gtx.Now`). An
animation in progress asks for the next frame by itself, so there is no
ticker to run.

```go
// A value that glides to its target (a knob, a highlight, a width).
var x animation.Value
pos := x.Animate(gtx, target, animation.Quick)

// A one-shot transition (a screen fading in, a toast rising).
var in animation.Tween
in.Start(gtx.Now, animation.Fade)
p := in.Progress(gtx) // 0 → 1, eased; 1 once done
animation.Rise(gtx, p, 10, screen)
```

- **Durations:** `Quick` (180 ms), `Press`, `Fade`, `Sheet`, `Push`
  (360 ms), close to the phones' own.
- **Curves:** `EaseOut` (the default), `EaseOutQuint` (sheets), `EaseIn`,
  `EaseInOut`, `Overshoot`, `Linear`. Set `Value.Curve` or `Tween.Curve`.
- **Transforms:** `Squeeze` (pressed), `Scale`, `Opacity`, `Rise` (fade in
  while rising), `Grow` (fade in while growing), `Slide`, and `Breathe`
  (a slow pulse, for a recording dot).
- **Press feedback:** `animation.Pressed(gtx, &clickable)` is 1 while pressed
  and eases back to 0 after, so even a tap shorter than a frame shows. It
  needs no state beyond Gio's own.
- **Keyed state:** `animation.Store` keeps a `Value` per key. Every theme has
  one (`th.Anim`), and components key it by your widget state.
- **Reduced motion:** `animation.SetReduced(true)` makes every change instant
  and stops all extra frames, for the system's accessibility setting, for
  screenshots and for tests.

### Springs

A `Spring` moves toward its target like a mass on a damped spring. It
keeps its velocity when the target changes mid-flight, and it can start
from a finger's fling, so things let go after a drag settle naturally:

```go
var x animation.Spring // the zero Spring is SpringDefault: quick, barely overshooting
pos := x.Animate(gtx, target)

// a drag let go:
x.Fling(velocity) // units a second, from gesturex.Swipe.Speed
```

`SpringBouncy` overshoots and rings, and `SpringGentle` settles slowly.
Set `Stiffness`, `Damping` and `Mass` for your own.

### Timed animations

`Animation` is a timed animation with the usual controls:

```go
pulse := animation.Animation{Duration: time.Second, Curve: animation.EaseInOut,
	Repeat: animation.Forever, Reverse: true}
pulse.Start(gtx.Now)
s := animation.Lerp(1, 1.08, pulse.Value(gtx)) // each frame

intro := animation.Animation{Duration: animation.Fade, Delay: animation.Stagger(i, 40*time.Millisecond)}
```

`Repeat` is the number of runs after the first, `Reverse` runs every
other run backward, `Delay` waits before the first run, and `Finished`
reports, once, that it ended. `Keyframes` pass a value through points of
a run, each with its own curve:

```go
bounce := animation.Keyframes{{At: 0, Value: 0}, {At: .6, Value: 1.1, Curve: animation.EaseOut}, {At: 1, Value: 1}}
scale := bounce.At(intro.Value(gtx))
```

### Colours, points, anything

`Glide[T]` is `Value` for any type you can interpolate:

```go
var bg = animation.Glide[color.NRGBA]{Lerp: animation.LerpColor}
fill := bg.Animate(gtx, target, animation.Quick) // cross-fades the colour when target changes
```

`LerpColor` and `LerpPoint` come ready, and a `Lerp` of your own handles
rectangles, insets or anything else.

### Switching views in place

`Switcher` animates between views when a key changes: the steps of a
form, a loaded view replacing a spinner, a tab's content. The old view
leaves as a snapshot while the new one is drawn live:

```go
var steps animation.Switcher
steps.Kind = animation.SlideForward // SlideBack going back; FadeThrough, RiseThrough, ScaleThrough
steps.Layout(gtx, step, func(gtx C) D { return stepView(gtx, step) })
```

Slides follow the reading direction.

### Shake

`Shake(gtx, t, amplitude, w)` shakes w sideways as t runs from 0 to 1,
the way a field refuses a wrong password. Drive it with an `Animation` of
about 450 ms started on the error.

### Screen transitions

`animation.Layer` records part of the screen each frame and can freeze the
last frame as a snapshot. `animation.Transition` animates between that
snapshot and the live screen. The kinds are `PushIn`, `PopOut`,
`CrossFade`, `RiseIn`, `FallOut`, `ZoomIn` and `ZoomOut`, and slides
follow the reading direction. `nav.Stack` and `sheet.Sheet` are built on
them, and you can use them for any part of a screen that changes:

```go
var layer animation.Layer
var tr animation.Transition

// when the content changes:
tr = animation.Transition{Kind: animation.CrossFade, Start: gtx.Now, Duration: animation.Fade}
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
| `Swipe` | Follows a finger along an axis and springs back if let go short. `Update` reports true when a release goes through (past `Threshold` of the extent, or faster than `Fling` over the finger's last 100 ms; a negative `Fling` leaves it to the distance), and `Done` says where it was let go. It takes the finger only past `Slop` (8 dp) its way, so taps reach what is under it. An area that moves with the swipe sets `Origin` to where it is, so the finger is followed on the screen. `FollowText` flips horizontal swipes in right-to-left languages. Sheets and the stack use it |
| `LongPress` | Fires once when a `Clickable` is held (450 ms by default). `Fired()` lets you ignore the click that follows |
| `Hold` | A press held for a `Duration`, with `Progress` to show it (a destructive action, hidden developer settings) |
| `FocusArea` | A tap anywhere in a field's box focuses the editor and raises the keyboard. It needs no state. `kit.Input` uses it |
| `EditorEvents`, `LineEditor` | Read an editor's changes and Enter; set up a single-line, submitting, masked field |
| `KeepVisible` | Scroll a list so the child with the focused field stays above the keyboard |
| `BlockInput` | Swallow input over an area (a bar over a list, a screen that is moving) |
| `Keys`, `Back` | Keyboard shortcuts; Escape and Android's Back |
| `Confirm` | Tap again within 4 s to confirm ("Delete" becomes "Tap again to delete"); `Wake(gtx)` each frame turns the label back when time runs out |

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
