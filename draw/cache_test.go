package draw

import (
	"testing"

	"gioui.org/f32"
	"gioui.org/op/clip"
)

// A shape drawn frame after frame is built once.
func TestShapesBuiltOnce(t *testing.T) {
	builds := 0
	k := shapeKey{kind: kindRRect, w: 123456, h: 7}
	for range 5 {
		cache.get(k, func(p *clip.Path) {
			builds++
			p.MoveTo(f32.Pt(0, 0))
			p.LineTo(f32.Pt(1, 1))
		})
	}
	if builds != 1 {
		t.Fatalf("built %d times, want once", builds)
	}
}

// The cache keeps two generations of shapes: it forgets those not drawn
// lately and never grows past them.
func TestShapesForgotten(t *testing.T) {
	s := shapes{cur: map[shapeKey]clip.PathSpec{}}
	build := func(p *clip.Path) { p.MoveTo(f32.Pt(0, 0)) }
	for i := range 5 * shapeCacheSize {
		s.get(shapeKey{kind: kindEllipse, w: int32(i)}, build)
	}
	if n := len(s.cur) + len(s.prev); n > 2*shapeCacheSize {
		t.Fatalf("%d shapes kept", n)
	}
	// One drawn every frame stays.
	keep := shapeKey{kind: kindRing, w: -1}
	builds := 0
	for i := range 5 * shapeCacheSize {
		s.get(keep, func(p *clip.Path) { builds++; build(p) })
		s.get(shapeKey{kind: kindOutline, w: int32(i)}, build)
	}
	if builds != 1 {
		t.Fatalf("a shape in use was built %d times", builds)
	}
}
