// Package icon draws icons: vector icons written as SVG markup (a
// built-in set of 24 × 24 outline icons with round strokes, or your own),
// Gio's IconVG icons (such as Material's), and the platform's own symbols
// (SF Symbols on iOS) through a Symbols provider.
//
// Every icon is an Icon: it draws itself in a size × size square in one
// colour, and icons that point along the line of text (back, send, reply)
// mirror in right-to-left locales.
//
//	icon.Search.Layout(gtx, 22, th.Palette.Muted)
//	star := icon.MustParse("star", `<path d="m12 3 2.8 5.7 6.2.9-4.5 4.4 1 6.2L12 17.3 6.5 20.2l1-6.2L3 9.6l6.2-.9z"/>`)
package icon

import (
	"image"
	"image/color"
	"sync"

	"gioui.org/f32"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"

	"ella.to/uiext/draw"
)

// Icon is something that draws itself in a size × size square in colour c.
type Icon interface {
	Layout(gtx layout.Context, size unit.Dp, c color.NRGBA) layout.Dimensions
}

// Widget is ic as a layout.Widget at size and colour.
func Widget(ic Icon, size unit.Dp, c color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if ic == nil {
			return layout.Dimensions{}
		}
		return ic.Layout(gtx, size, c)
	}
}

// Vector is an icon drawn from SVG markup. Make one with Parse or
// MustParse.
type Vector struct {
	// Name identifies the icon (in a Set, in error messages).
	Name string
	// ViewBox is the side of the square the markup is drawn in; zero is 24.
	ViewBox float32
	// Stroke is the stroke width in view box units; zero is 2.
	Stroke float32
	// Mirror flips the icon in right-to-left locales: for icons that point
	// along the line of text.
	Mirror bool
	// Symbol is the platform symbol to draw instead, when a Symbols
	// provider is set and has it (an SF Symbol name).
	Symbol string

	markup string
	once   sync.Once
	shapes []shape
	err    error

	mu    sync.Mutex
	sized map[int][]part // the paths at a size in pixels
}

// part is one of an icon's paths at a size: filled, or stroked width
// pixels wide; dots are the round caps of open strokes.
type part struct {
	path  clip.PathSpec
	width float32 // 0: filled
	dots  []image.Rectangle
}

// Option changes a Vector made by Parse.
type Option func(*Vector)

// Mirrored makes the icon mirror in right-to-left locales.
func Mirrored() Option { return func(v *Vector) { v.Mirror = true } }

// ViewBox sets the side of the markup's square (24 by default).
func ViewBox(side float32) Option { return func(v *Vector) { v.ViewBox = side } }

// StrokeWidth sets the stroke width in view box units (2 by default).
func StrokeWidth(w float32) Option { return func(v *Vector) { v.Stroke = w } }

// Symbol names the platform symbol to prefer (see SetSymbols).
func Symbol(name string) Option { return func(v *Vector) { v.Symbol = name } }

// Parse makes a vector icon of SVG markup: the elements inside an <svg>,
// such as `<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>`.
// Shapes are stroked unless they have a fill other than "none".
func Parse(name, markup string, opts ...Option) (*Vector, error) {
	v := &Vector{Name: name, markup: markup}
	for _, o := range opts {
		o(v)
	}
	v.shapes, v.err = parseSVG(markup)
	v.once.Do(func() {})
	return v, v.err
}

// MustParse is Parse for markup known to be good: it panics on error.
func MustParse(name, markup string, opts ...Option) *Vector {
	v, err := Parse(name, markup, opts...)
	if err != nil {
		panic(err)
	}
	return v
}

// lazy makes a vector parsed on first use (the built-in set).
func lazy(name, markup string, opts ...Option) *Vector {
	v := &Vector{Name: name, markup: markup}
	for _, o := range opts {
		o(v)
	}
	return v
}

func (v *Vector) parsed() []shape {
	v.once.Do(func() { v.shapes, v.err = parseSVG(v.markup) })
	return v.shapes
}

// Markup is the icon's SVG markup.
func (v *Vector) Markup() string { return v.markup }

// Layout draws the icon size dp square in c.
func (v *Vector) Layout(gtx layout.Context, size unit.Dp, c color.NRGBA) layout.Dimensions {
	px := gtx.Dp(size)
	dims := layout.Dimensions{Size: image.Pt(px, px)}
	if px <= 0 {
		return dims
	}
	if v.Mirror && gtx.Locale.Direction.Progression() == system.TowardOrigin {
		defer op.Affine(f32.Affine2D{}.Scale(f32.Pt(float32(px)/2, 0), f32.Pt(-1, 1))).Push(gtx.Ops).Pop()
	}
	if v.Symbol != "" && drawSymbol(gtx, v.Symbol, px, c) {
		return dims
	}
	vb := v.ViewBox
	if vb == 0 {
		vb = 24
	}
	sw := v.Stroke
	if sw == 0 {
		sw = 2
	}
	for _, pt := range v.parts(px, scale(px, vb), sw) {
		if pt.width == 0 {
			paint.FillShape(gtx.Ops, c, clip.Outline{Path: pt.path}.Op())
		} else {
			paint.FillShape(gtx.Ops, c, clip.Stroke{Path: pt.path, Width: pt.width}.Op())
		}
		for _, d := range pt.dots {
			st := draw.PushEllipse(gtx, d)
			paint.ColorOp{Color: c}.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			st.Pop()
		}
	}
	return dims
}

func scale(px int, vb float32) float32 { return float32(px) / vb }

// parts are the icon's paths at px pixels, built once and kept in ops of
// their own: Gio turns a path into triangles for the GPU once and keeps
// them while the path's ops stay the same, so an icon drawn every frame
// costs nothing after the first.
func (v *Vector) parts(px int, scale, sw float32) []part {
	v.mu.Lock()
	defer v.mu.Unlock()
	if ps, ok := v.sized[px]; ok {
		return ps
	}
	ops := new(op.Ops)
	var ps []part
	for _, s := range v.parsed() {
		if s.fill {
			for _, sub := range s.subs {
				ps = append(ps, part{path: buildPath(ops, sub, scale, true)})
			}
			continue
		}
		w := sw
		if s.width > 0 {
			w = s.width
		}
		w *= scale
		for _, sub := range s.subs {
			if len(sub.segs) == 0 {
				continue
			}
			pt := part{path: buildPath(ops, sub, scale, false), width: w}
			if !sub.closed {
				// Round caps: Gio's strokes end square.
				pt.dots = append(pt.dots, dotRect(sub.start.Mul(scale), w/2), dotRect(sub.segs[len(sub.segs)-1].to.Mul(scale), w/2))
			}
			ps = append(ps, pt)
		}
	}
	if v.sized == nil || len(v.sized) > 16 {
		v.sized = map[int][]part{}
	}
	v.sized[px] = ps
	return ps
}

func dotRect(c f32.Point, r float32) image.Rectangle {
	return image.Rect(int(c.X-r+.5), int(c.Y-r+.5), int(c.X+r+.5), int(c.Y+r+.5))
}

func buildPath(ops *op.Ops, sub subpath, scale float32, closeIt bool) clip.PathSpec {
	var p clip.Path
	p.Begin(ops)
	p.MoveTo(sub.start.Mul(scale))
	for _, s := range sub.segs {
		if s.cubic {
			p.CubeTo(s.c1.Mul(scale), s.c2.Mul(scale), s.to.Mul(scale))
		} else {
			p.LineTo(s.to.Mul(scale))
		}
	}
	if sub.closed || closeIt {
		p.Close()
	}
	return p.End()
}

// Material is an IconVG icon (Gio's widget.Icon, as made from
// golang.org/x/exp/shiny/materialdesign/icons).
type Material struct {
	Icon *widget.Icon
	// Mirror flips the icon in right-to-left locales.
	Mirror bool
	// Symbol is the platform symbol to prefer (see SetSymbols).
	Symbol string
}

// FromIconVG makes an icon of IconVG data; it panics on bad data (icons
// are compiled in).
func FromIconVG(data []byte) *Material {
	ic, err := widget.NewIcon(data)
	if err != nil {
		panic(err)
	}
	return &Material{Icon: ic}
}

// Layout draws the icon size dp square in c.
func (m *Material) Layout(gtx layout.Context, size unit.Dp, c color.NRGBA) layout.Dimensions {
	px := gtx.Dp(size)
	if m.Mirror && gtx.Locale.Direction.Progression() == system.TowardOrigin {
		defer op.Affine(f32.Affine2D{}.Scale(f32.Pt(float32(px)/2, 0), f32.Pt(-1, 1))).Push(gtx.Ops).Pop()
	}
	if m.Symbol != "" && drawSymbol(gtx, m.Symbol, px, c) {
		return layout.Dimensions{Size: image.Pt(px, px)}
	}
	gtx.Constraints = layout.Exact(image.Pt(px, px))
	return m.Icon.Layout(gtx, c)
}

// Func adapts a drawing function to Icon: it gets the size in pixels.
type Func func(gtx layout.Context, px int, c color.NRGBA)

// Layout calls f.
func (f Func) Layout(gtx layout.Context, size unit.Dp, c color.NRGBA) layout.Dimensions {
	px := gtx.Dp(size)
	f(gtx, px, c)
	return layout.Dimensions{Size: image.Pt(px, px)}
}

// Set is a collection of icons by name, for apps that pick icons from
// data (a settings file, a server).
type Set map[string]Icon

// Get returns the named icon, or fallback when there is none.
func (s Set) Get(name string, fallback Icon) Icon {
	if ic, ok := s[name]; ok {
		return ic
	}
	return fallback
}
