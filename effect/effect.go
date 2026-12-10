// Package effect holds decorative effects that draw attention to
// something arriving: a "decrypt" reveal that scrambles text into place
// over a mosaic that sharpens (a message arriving in a chat), a rise and
// fade for new items in a list, and shimmering skeletons for content
// still loading.
//
// Effects are keyed by an id (a message id) and kept in a Store, which
// forgets them when they finish.
package effect

import (
	"image"
	"image/color"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"ella.to/uiext/animation"
	"ella.to/uiext/draw"
)

// Store keeps when each keyed effect started. The zero Store is ready.
type Store struct {
	started map[string]time.Time
}

// Start begins the effect for id at its next frame.
func (s *Store) Start(id string) {
	if s.started == nil {
		s.started = map[string]time.Time{}
	}
	s.started[id] = time.Time{}
}

// Has reports whether id's effect is pending or running.
func (s *Store) Has(id string) bool {
	_, ok := s.started[id]
	return ok
}

// Progress is how far id's effect of duration dur has come at the frame,
// 0 to 1; 1 for ids without an effect. It asks for frames while it runs
// and forgets the effect when done.
func (s *Store) Progress(gtx layout.Context, id string, dur time.Duration) float32 {
	at, ok := s.started[id]
	if !ok || animation.Reduced() {
		delete(s.started, id)
		return 1
	}
	if at.IsZero() {
		at = gtx.Now
		s.started[id] = at
	}
	p := animation.Progress(at, gtx.Now, dur)
	if p >= 1 {
		delete(s.started, id)
		return 1
	}
	animation.Invalidate(gtx)
	return max(p, 0)
}

// Glyphs are the characters Scramble draws for text not yet revealed.
const Glyphs = "01ABCDEFabcdef#%&$@*+=<>/\\|░▒▓█"

var glyphRunes = []rune(Glyphs)

// Scramble shows the first revealed characters of text and flickering
// glyphs for the rest; spaces stay, so the shape of the text shows. seed
// keeps the glyphs of one text its own; frame changes them (use the time
// in steps of 45 ms: ScrambleFrame).
func Scramble(text string, revealed int, seed string, frame int) string {
	var b strings.Builder
	i := 0
	for _, r := range text {
		switch {
		case i < revealed || r == ' ' || r == '\n' || r == '\t':
			b.WriteRune(r)
		default:
			b.WriteRune(glyphRunes[Hash(seed, i, frame)%uint32(len(glyphRunes))])
		}
		i++
	}
	return b.String()
}

// ScrambleFrame is the glyphs' frame number at now: a new one every 45 ms.
func ScrambleFrame(now time.Time) int { return int(now.UnixMilli() / 45) }

// Reveal is text scrambled for progress p (0 to 1): most characters settle
// late, like a real decryption.
func Reveal(text string, p float32, seed string, now time.Time) string {
	if p >= 1 || text == "" {
		return text
	}
	n := len([]rune(text))
	return Scramble(text, int(float32(n)*p*p), seed, ScrambleFrame(now))
}

// Hash mixes a string and two numbers into a well-spread number.
func Hash(s string, a, b int) uint32 {
	h := uint32(2166136261)
	for i := 0; i < len(s); i++ {
		h = (h ^ uint32(s[i])) * 16777619
	}
	h = (h ^ uint32(a)) * 16777619
	h = (h ^ uint32(b)) * 16777619
	h ^= h >> 13
	h *= 0x5bd1e995
	h ^= h >> 15
	return h
}

// Mosaic covers the clip shape rr with a grid of cells of base's colour
// that shrink and fade as progress goes from 0 to 1: what is under looks
// pixelated, then sharpens. seed keeps one mosaic's pattern its own.
func Mosaic(gtx layout.Context, rr clip.RRect, base color.NRGBA, progress float32, seed string) {
	if progress >= 1 {
		return
	}
	defer rr.Push(gtx.Ops).Pop()
	r := rr.Rect
	cell := max(2, gtx.Dp(unit.Dp(12-8*progress))) // 12 dp to 4 dp
	fade := 1 - progress
	// Four layers of brightness and opacity, one path each.
	for layer := range uint32(4) {
		var p clip.Path
		p.Begin(gtx.Ops)
		for y, row := r.Min.Y, 0; y < r.Max.Y; y, row = y+cell, row+1 {
			for x, col := r.Min.X, 0; x < r.Max.X; x, col = x+cell, col+1 {
				if Hash(seed, row*1000+col, cell)%5 != layer {
					continue // another layer, or a hole where content shows
				}
				x2, y2 := min(x+cell, r.Max.X), min(y+cell, r.Max.Y)
				p.MoveTo(f32.Pt(float32(x), float32(y)))
				p.LineTo(f32.Pt(float32(x2), float32(y)))
				p.LineTo(f32.Pt(float32(x2), float32(y2)))
				p.LineTo(f32.Pt(float32(x), float32(y2)))
				p.Close()
			}
		}
		c := draw.Lighten(base, float32(layer)*0.05)
		c.A = uint8(float32(255-int(layer)*45) * fade)
		paint.FillShape(gtx.Ops, c, clip.Outline{Path: p.End()}.Op())
	}
}

// Appear lays w out rising a little and fading in while id's effect in s
// runs (dur long): a message or a row that just arrived.
func Appear(gtx layout.Context, s *Store, id string, dur time.Duration, w layout.Widget) layout.Dimensions {
	if !s.Has(id) {
		return w(gtx)
	}
	p := animation.EaseOut(s.Progress(gtx, id, dur))
	return animation.Rise(gtx, p, 14, w)
}

// Skeleton is a placeholder for content still loading: a rounded block
// with a sheen that sweeps across it.
type Skeleton struct {
	Color  color.NRGBA // the block
	Sheen  color.NRGBA // the moving highlight
	Radius unit.Dp
	// Period is one sweep; zero is 1.4 s.
	Period time.Duration
}

// Layout draws the block at size (dp; a zero width takes the
// constraints' maximum).
func (s Skeleton) Layout(gtx layout.Context, width, height unit.Dp) layout.Dimensions {
	w := gtx.Dp(width)
	if w == 0 {
		w = gtx.Constraints.Max.X
	}
	sz := image.Pt(w, gtx.Dp(height))
	rr := draw.RRect(draw.Rect(sz), draw.Uniform(gtx.Dp(s.Radius)))
	paint.FillShape(gtx.Ops, s.Color, rr.Op(gtx.Ops))
	if animation.Reduced() {
		return layout.Dimensions{Size: sz}
	}
	period := s.Period
	if period == 0 {
		period = 1400 * time.Millisecond
	}
	// The sheen's position across a span wider than the window, so blocks
	// in a column sweep together.
	span := float32(gtx.Constraints.Max.X) * 2
	t := float32(gtx.Now.UnixMilli()%period.Milliseconds()) / float32(period.Milliseconds())
	x := -span/2 + span*t
	band := float32(gtx.Dp(120))
	defer rr.Push(gtx.Ops).Pop()
	clear := s.Sheen
	clear.A = 0
	g := paint.LinearGradientOp{Stop1: f32.Pt(x-band, 0), Color1: clear, Stop2: f32.Pt(x, 0), Color2: s.Sheen}
	func() {
		defer clip.Rect{Min: image.Pt(int(x-band), 0), Max: image.Pt(int(x), sz.Y)}.Push(gtx.Ops).Pop()
		g.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
	}()
	g = paint.LinearGradientOp{Stop1: f32.Pt(x, 0), Color1: s.Sheen, Stop2: f32.Pt(x+band, 0), Color2: clear}
	func() {
		defer clip.Rect{Min: image.Pt(int(x), 0), Max: image.Pt(int(x+band), sz.Y)}.Push(gtx.Ops).Pop()
		g.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
	}()
	gtx.Execute(op.InvalidateCmd{})
	return layout.Dimensions{Size: sz}
}
