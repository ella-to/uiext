package animation

import (
	"image"
	"image/color"
	"time"

	"gioui.org/f32"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"ella.to/uiext/draw"
)

// Layer records part of the screen into buffers of its own every frame
// and keeps the last frame's recording when asked: a snapshot of the
// screen being left, which can slide, fade or fall away while the new
// screen is drawn live (as the phones' own apps animate screen changes).
//
// The zero Layer is ready to use.
type Layer struct {
	ops      [4]op.Ops
	inited   bool
	last     int // the buffer of the last committed frame (-1: none)
	lastCall op.CallOp
	frozen   int // the buffer an outgoing transition draws (-1: none)
	cur      int // this frame's buffer (-1: not recorded)
	curCall  op.CallOp
}

func (l *Layer) init() {
	if !l.inited {
		l.last, l.frozen, l.cur, l.inited = -1, -1, -1, true
	}
}

// Record lays w out into a buffer of the layer and returns the recording,
// to be added to gtx.Ops (directly or through a Transition).
func (l *Layer) Record(gtx layout.Context, w func(gtx layout.Context)) op.CallOp {
	l.init()
	i := 0
	for i == l.last || i == l.frozen {
		i++
	}
	l.ops[i].Reset()
	gtx.Ops = &l.ops[i]
	m := op.Record(gtx.Ops)
	w(gtx)
	l.cur, l.curCall = i, m.Stop()
	return l.curCall
}

// Commit makes this frame's recording the last one, the one Freeze keeps.
// Call it once a frame, after drawing.
func (l *Layer) Commit() {
	l.init()
	if l.cur >= 0 {
		l.last, l.lastCall = l.cur, l.curCall
	}
	l.cur = -1
}

// Freeze keeps the last committed recording for an outgoing transition. It
// reports false when nothing was recorded yet.
func (l *Layer) Freeze() (op.CallOp, bool) {
	l.init()
	if l.last < 0 {
		return op.CallOp{}, false
	}
	l.frozen = l.last
	return l.lastCall, true
}

// Release lets go of the frozen recording (its transition ended).
func (l *Layer) Release() { l.frozen = -1 }

// Kind is the kind of a screen transition.
type Kind uint8

const (
	None      Kind = iota
	PushIn         // the new screen slides in from the trailing edge over the old
	PopOut         // the old screen slides out to the trailing edge, uncovering the new
	CrossFade      // the old screen fades out over the new one
	RiseIn         // the new screen (a sheet) rises from the bottom
	FallOut        // the old screen (a sheet) falls away
	ZoomIn         // the new screen fades in, growing slightly
	ZoomOut        // the old screen fades out, shrinking slightly
)

// Transition animates between the recording of the screen being left
// (Out, from Layer.Freeze) and the live recording of the new one.
type Transition struct {
	Kind     Kind
	Start    time.Time
	Duration time.Duration
	Out      op.CallOp // the outgoing screen (RiseIn and ZoomIn need none)
	HasOut   bool
	// From starts the transition part way (0 to 1): a screen swiped or a
	// sheet dragged halfway and let go continues from there.
	From float32
	// Curve eases the transition; nil is EaseOut.
	Curve Curve
	// Shadow is the colour of the edge shadow of the sliding screen and
	// the dimming of the covered one; zero is black.
	Shadow color.NRGBA
}

// Running reports whether the transition is under way at now.
func (t *Transition) Running(now time.Time) bool {
	return t.Kind != None && !Reduced() && now.Before(t.Start.Add(t.Duration))
}

// P is the transition's eased progress at now, from From to 1.
func (t *Transition) P(now time.Time) float32 {
	c := t.Curve
	if c == nil {
		c = EaseOut
	}
	return Lerp(t.From, 1, c(Progress(t.Start, now, t.Duration)))
}

// Layout draws the transition between t.Out and in, filling the
// constraints' maximum. When the transition is not running it draws in.
// Slides follow the reading direction: in right-to-left locales screens
// come from the left.
func (t *Transition) Layout(gtx layout.Context, in op.CallOp) {
	if !t.Running(gtx.Now) {
		in.Add(gtx.Ops)
		return
	}
	size := gtx.Constraints.Max
	p := t.P(gtx.Now)
	shadow := t.Shadow
	if shadow == (color.NRGBA{}) {
		shadow = color.NRGBA{A: 255}
	}
	switch t.Kind {
	case CrossFade:
		in.Add(gtx.Ops)
		if t.HasOut {
			s := paint.PushOpacity(gtx.Ops, 1-p)
			t.Out.Add(gtx.Ops)
			s.Pop()
		}
	case RiseIn, FallOut:
		v, call := p, in // how far up the sheet is
		if t.Kind == FallOut {
			v, call = 1-p, t.Out
			in.Add(gtx.Ops)
			if !t.HasOut {
				return
			}
		}
		y := int(float32(size.Y) * (1 - v))
		defer op.Offset(image.Pt(0, y)).Push(gtx.Ops).Pop()
		edge(gtx, image.Rect(0, -gtx.Dp(16), size.X, 0), false, shadow, v)
		call.Add(gtx.Ops)
	case ZoomIn, ZoomOut:
		v, call := p, in
		if t.Kind == ZoomOut {
			v, call = 1-p, t.Out
			in.Add(gtx.Ops)
			if !t.HasOut {
				return
			}
		}
		s := 0.96 + 0.04*v
		c := f32.Pt(float32(size.X)/2, float32(size.Y)/2)
		defer op.Affine(f32.Affine2D{}.Scale(c, f32.Pt(s, s))).Push(gtx.Ops).Pop()
		defer draw.Opacity(gtx, v).Pop()
		call.Add(gtx.Ops)
	case PushIn, PopOut:
		under, over, v := t.Out, in, p // push: the new screen slides in over the old
		if t.Kind == PopOut {
			under, over, v = in, t.Out, 1-p
		}
		if !t.HasOut {
			in.Add(gtx.Ops)
			return
		}
		SlideOver(gtx, under, over, v, shadow)
	default:
		in.Add(gtx.Ops)
	}
}

// SlideOver draws over sliding across under: v is how far over is in (0:
// off to the trailing edge, 1: in place). under moves a little toward the
// leading edge and dims as it is covered. Used by push and pop
// transitions and by swipe-back gestures.
func SlideOver(gtx layout.Context, under, over op.CallOp, v float32, shadow color.NRGBA) {
	size := gtx.Constraints.Max
	w := float32(size.X)
	defer MirrorRTL(gtx, size.X).Pop()
	func() {
		defer op.Offset(image.Pt(-int(w*0.28*v), 0)).Push(gtx.Ops).Pop()
		AddUnmirrored(gtx, size.X, under)
		paint.FillShape(gtx.Ops, color.NRGBA{R: shadow.R, G: shadow.G, B: shadow.B, A: uint8(0.22 * v * 255)}, clip.Rect{Max: size}.Op())
	}()
	defer op.Offset(image.Pt(int(w*(1-v)), 0)).Push(gtx.Ops).Pop()
	edge(gtx, image.Rect(-gtx.Dp(14), 0, 0, size.Y), true, shadow, v)
	AddUnmirrored(gtx, size.X, over)
}

// MirrorRTL flips what follows left to right in right-to-left locales
// (slides, swipes). Draw screens inside it with AddUnmirrored so their
// content stays the right way round.
func MirrorRTL(gtx layout.Context, width int) op.TransformStack {
	if gtx.Locale.Direction.Progression() != system.TowardOrigin {
		return op.Offset(image.Point{}).Push(gtx.Ops)
	}
	return op.Affine(f32.Affine2D{}.Scale(f32.Pt(float32(width)/2, 0), f32.Pt(-1, 1))).Push(gtx.Ops)
}

// AddUnmirrored adds call inside a MirrorRTL, undoing the mirror for it.
func AddUnmirrored(gtx layout.Context, width int, call op.CallOp) {
	defer MirrorRTL(gtx, width).Pop()
	call.Add(gtx.Ops)
}

func edge(gtx layout.Context, r image.Rectangle, vertical bool, c color.NRGBA, strength float32) {
	a := uint8(70 * strength * float32(c.A) / 255)
	if a == 0 {
		return
	}
	g := paint.LinearGradientOp{Color1: color.NRGBA{R: c.R, G: c.G, B: c.B}, Color2: color.NRGBA{R: c.R, G: c.G, B: c.B, A: a}}
	if vertical {
		g.Stop1, g.Stop2 = f32.Pt(float32(r.Min.X), 0), f32.Pt(float32(r.Max.X), 0)
	} else {
		g.Stop1, g.Stop2 = f32.Pt(0, float32(r.Min.Y)), f32.Pt(0, float32(r.Max.Y))
	}
	defer clip.Rect(r).Push(gtx.Ops).Pop()
	g.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}
