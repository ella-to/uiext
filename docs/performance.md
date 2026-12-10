# Drawing fast

A phone has 8 ms to draw a frame at 120 Hz and 16 ms at 60 Hz. Laying a
screen out in Gio is quick, a fraction of a millisecond. Turning what it
drew into work for the GPU is often what takes the time, and that is
where a sheet or a page that slides starts to stutter.

uiext draws its components with the following in mind. Do the same in what
you draw yourself.

## Shapes are kept across frames

Gio turns every path into triangles for the GPU. It keeps them from frame
to frame, but only while the path's op is the same op. A path recorded
into the frame's `op.Ops` is a new op every frame, because those ops are
reset. So `clip.RRect{...}.Op(gtx.Ops)` in a widget drawn every frame
builds that rounded rectangle again and uploads it again, every frame.

Package `draw` records each shape once, at the origin, into ops of its own,
and moves it into place. Gio then builds a shape once and draws it from its
cache for as long as it is on screen. Moving a shape doesn't count as a
change, but scaling it does.

```go
draw.Fill(gtx, r, radius, c)              // a rounded rectangle
draw.FillCorners(gtx, r, draw.Top(r), c)  // with its own corners
draw.Stroke(gtx, r, radius, 1.5, c)       // an outline
draw.Circle(gtx, d, c)
draw.Ring(gtx, centre, radius, width, c)

// A rounded clip, for what is drawn inside it:
defer draw.PushRRect(gtx, r, draw.Uniform(radius)).Pop()
defer draw.PushEllipse(gtx, r).Pop()
```

Icons work the same way: a vector icon keeps its paths for each size it is
drawn at. Text is already kept this way by Gio's shaper.

Shapes whose size changes every frame (a bar growing, an arc sweeping)
can't be kept. Build those as usual.

## Outlines are filled, not stroked

`clip.Stroke` expands a path into its outline on the CPU, every frame. On a
screen of outlined cards and fields that was most of a frame's time.
`draw.Stroke`, `draw.Ring` and `draw.Arc` fill the band between two
outlines instead. They look the same and cost a fill.

## Opacity layers draw offscreen

`paint.PushOpacity` draws everything inside it into a texture of its own,
then blends that texture onto the screen. It does this even at opacity 1.
Over a whole screen, that is a second screen's worth of drawing, every
frame. `draw.Opacity` pushes a layer only while something is fading, and
adds nothing at 1. uiext's fades, toasts, dialogs and large titles use it:

```go
defer draw.Opacity(gtx, o).Pop()
```

## Measure

Gio's headless window renders with the GPU, so you can measure frames in a
benchmark:

```go
win, _ := headless.NewWindow(w, h)
for i := 0; i < b.N; i++ {
	ops.Reset()
	app.Layout(layout.Context{Ops: &ops, Now: now, ...})
	win.Frame(&ops)   // encoding the frame for the GPU: the CPU's part
	now = now.Add(8 * time.Millisecond)
}
```

Profile it with `-cpuprofile`. Time spent in `gpu.(*drawOps).buildVerts`,
`gpu.buildPath` or `stroke.StrokePathCommands` comes from paths built
fresh every frame.
