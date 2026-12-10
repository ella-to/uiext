package draw

import (
	"image"
	"math"
	"sync"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
)

// Shapes are cached across frames.
//
// Gio turns a path into triangles for the GPU and keeps them for as long
// as the path's op stays the same, which a path recorded into a frame's
// ops never does: the frame's ops are reset each frame. So every rounded
// card, field, button and outline on a screen was built and uploaded to
// the GPU again every frame, most of the time a frame took.
//
// Here each shape is recorded once, at the origin, into ops of its own,
// and drawn from there, moved into place: Gio builds it once and draws it
// from its cache for as long as it is on screen (a move does not count as
// a change; a scale does). Text is drawn the same way by Gio's shaper.

type shapeKind uint8

const (
	kindRRect shapeKind = iota + 1
	kindOutline
	kindEllipse
	kindRing
)

type shapeKey struct {
	kind           shapeKind
	w, h           int32
	nw, ne, se, sw int32
	width          uint32 // an outline's or a ring's width, as float32 bits
}

type shapes struct {
	mu        sync.Mutex
	cur, prev map[shapeKey]clip.PathSpec
}

// shapeCacheSize is how many shapes the cache holds before it starts
// forgetting those not drawn lately: a generation is that many shapes,
// and two are kept.
const shapeCacheSize = 1024

var cache = shapes{cur: map[shapeKey]clip.PathSpec{}}

func (s *shapes) get(k shapeKey, build func(p *clip.Path)) clip.PathSpec {
	s.mu.Lock()
	defer s.mu.Unlock()
	if spec, ok := s.cur[k]; ok {
		return spec
	}
	spec, ok := s.prev[k]
	if !ok {
		// Each shape has ops of its own: they are never reset, so Gio
		// sees the same path every frame.
		ops := new(op.Ops)
		var p clip.Path
		p.Begin(ops)
		build(&p)
		spec = p.End()
	}
	if len(s.cur) >= shapeCacheSize {
		s.prev, s.cur = s.cur, make(map[shapeKey]clip.PathSpec, shapeCacheSize)
	}
	s.cur[k] = spec
	return spec
}

// push clips to spec, a shape at the origin, moved to at.
func push(gtx layout.Context, spec clip.PathSpec, at image.Point) clip.Stack {
	t := op.Offset(at).Push(gtx.Ops)
	st := clip.Outline{Path: spec}.Op().Push(gtx.Ops)
	t.Pop()
	return st
}

// PushRRect clips to r with corners cs (clamped to fit), as
// clip.RRect.Push does, but from a path cached across frames: use it for
// shapes drawn every frame. Pop the result.
func PushRRect(gtx layout.Context, r image.Rectangle, cs Corners) clip.Stack {
	cs = cs.clampTo(r)
	if cs == (Corners{}) {
		return clip.Rect(r).Push(gtx.Ops)
	}
	sz := r.Size()
	k := shapeKey{kind: kindRRect, w: int32(sz.X), h: int32(sz.Y),
		nw: int32(cs.NW), ne: int32(cs.NE), se: int32(cs.SE), sw: int32(cs.SW)}
	spec := cache.get(k, func(p *clip.Path) {
		rrectPath(p, fr(Rect(sz), 0), cornersF(cs, 0), false)
	})
	return push(gtx, spec, r.Min)
}

// PushEllipse clips to the ellipse in r, from a path cached across frames.
func PushEllipse(gtx layout.Context, r image.Rectangle) clip.Stack {
	sz := r.Size()
	k := shapeKey{kind: kindEllipse, w: int32(sz.X), h: int32(sz.Y)}
	spec := cache.get(k, func(p *clip.Path) {
		ellipsePath(p, f32.Pt(float32(sz.X)/2, float32(sz.Y)/2), float32(sz.X)/2, float32(sz.Y)/2, false)
	})
	return push(gtx, spec, r.Min)
}

// pushOutline clips to the band width wide along r's edge (corners cs).
func pushOutline(gtx layout.Context, r image.Rectangle, cs Corners, width float32) clip.Stack {
	sz := r.Size()
	k := shapeKey{kind: kindOutline, w: int32(sz.X), h: int32(sz.Y),
		nw: int32(cs.NW), ne: int32(cs.NE), se: int32(cs.SE), sw: int32(cs.SW), width: math.Float32bits(width)}
	spec := cache.get(k, func(p *clip.Path) {
		h := width / 2
		r := Rect(sz)
		rrectPath(p, fr(r, -h), cornersF(cs, h), false)
		if in := fr(r, h); in.Dx() > 0 && in.Dy() > 0 {
			rrectPath(p, in, cornersF(cs, -h), true)
		}
	})
	return push(gtx, spec, r.Min)
}

// pushRing clips to a circle's outline, radius r about the origin.
func pushRing(gtx layout.Context, c f32.Point, r, width float32) clip.Stack {
	k := shapeKey{kind: kindRing, w: int32(math.Float32bits(r)), width: math.Float32bits(width)}
	ro, ri := r+width/2, max(0, r-width/2)
	spec := cache.get(k, func(p *clip.Path) {
		ellipsePath(p, f32.Point{}, ro, ro, false)
		if ri > 0 {
			ellipsePath(p, f32.Point{}, ri, ri, true)
		}
	})
	// A ring is placed by its centre, which may fall between pixels.
	t := op.Affine(f32.Affine2D{}.Offset(c)).Push(gtx.Ops)
	st := clip.Outline{Path: spec}.Op().Push(gtx.Ops)
	t.Pop()
	return st
}

// ellipsePath adds the ellipse about c with radii rx, ry to p, clockwise
// on screen or, when reverse, anticlockwise.
func ellipsePath(p *clip.Path, c f32.Point, rx, ry float32, reverse bool) {
	const k = 4 * (math.Sqrt2 - 1) / 3
	kx, ky := rx*k, ry*k
	pt := func(x, y float32) f32.Point { return f32.Pt(c.X+x, c.Y+y) }
	p.MoveTo(pt(rx, 0))
	if !reverse {
		p.CubeTo(pt(rx, ky), pt(kx, ry), pt(0, ry))
		p.CubeTo(pt(-kx, ry), pt(-rx, ky), pt(-rx, 0))
		p.CubeTo(pt(-rx, -ky), pt(-kx, -ry), pt(0, -ry))
		p.CubeTo(pt(kx, -ry), pt(rx, -ky), pt(rx, 0))
	} else {
		p.CubeTo(pt(rx, -ky), pt(kx, -ry), pt(0, -ry))
		p.CubeTo(pt(-kx, -ry), pt(-rx, -ky), pt(-rx, 0))
		p.CubeTo(pt(-rx, ky), pt(-kx, ry), pt(0, ry))
		p.CubeTo(pt(kx, ry), pt(rx, ky), pt(rx, 0))
	}
	p.Close()
}
