package animation

import (
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
)

func ctx(now time.Time) layout.Context {
	return layout.Context{Ops: new(op.Ops), Now: now}
}

func TestCurvesEndpoints(t *testing.T) {
	for name, c := range map[string]Curve{"linear": Linear, "out": EaseOut, "quint": EaseOutQuint, "inout": EaseInOut, "in": EaseIn, "spring": Spring} {
		if c(0) > 0.001 || c(1) < 0.999 || c(1) > 1.001 {
			t.Errorf("%s: c(0)=%v c(1)=%v", name, c(0), c(1))
		}
	}
}

func TestValueGlides(t *testing.T) {
	t0 := time.Unix(1000, 0)
	var v Value
	if x := v.Animate(ctx(t0), 0, Quick); x != 0 {
		t.Fatalf("first target jumps in place: got %v", x)
	}
	v.Animate(ctx(t0), 1, Quick)
	mid := v.Animate(ctx(t0.Add(Quick/2)), 1, Quick)
	if mid <= 0 || mid >= 1 {
		t.Errorf("halfway value %v not between 0 and 1", mid)
	}
	if end := v.Animate(ctx(t0.Add(Quick)), 1, Quick); end != 1 {
		t.Errorf("end value %v", end)
	}
	// Retargeting mid-flight starts from where the value is.
	v.Animate(ctx(t0.Add(2*Quick)), 0, Quick)
	if x := v.At(t0.Add(2 * Quick)); x != 1 {
		t.Errorf("retarget starts at %v, want 1", x)
	}
}

func TestReduced(t *testing.T) {
	SetReduced(true)
	defer SetReduced(false)
	t0 := time.Unix(1000, 0)
	var v Value
	v.Animate(ctx(t0), 0, Quick)
	if x := v.Animate(ctx(t0), 1, Quick); x != 1 {
		t.Errorf("reduced motion: value %v, want 1 at once", x)
	}
	var tw Tween
	tw.Start(t0, time.Second)
	if p := tw.Progress(ctx(t0)); p != 1 {
		t.Errorf("reduced motion: tween progress %v", p)
	}
}

func TestTween(t *testing.T) {
	t0 := time.Unix(1000, 0)
	var tw Tween
	if p := tw.Progress(ctx(t0)); p != 1 || tw.Running() {
		t.Error("an unstarted tween is done")
	}
	tw.Start(t0, 100*time.Millisecond)
	if p := tw.Progress(ctx(t0.Add(50 * time.Millisecond))); p <= 0 || p >= 1 {
		t.Errorf("mid progress %v", p)
	}
	if p := tw.Progress(ctx(t0.Add(time.Second))); p != 1 || tw.Running() {
		t.Error("a finished tween stops")
	}
}

func TestLayerFreeze(t *testing.T) {
	var l Layer
	if _, ok := l.Freeze(); ok {
		t.Fatal("nothing recorded yet")
	}
	gtx := ctx(time.Now())
	l.Record(gtx, func(layout.Context) {})
	l.Commit()
	if _, ok := l.Freeze(); !ok {
		t.Fatal("a committed frame can be frozen")
	}
	// Recording while frozen must use another buffer.
	l.Record(gtx, func(layout.Context) {})
	if l.cur == l.frozen {
		t.Error("recorded over the frozen buffer")
	}
}

func TestStore(t *testing.T) {
	var s Store
	k := new(int)
	if v := s.Value(k); v != s.Value(k) {
		t.Error("same key, different values")
	}
	s.Forget(k)
	if s.Len() != 0 {
		t.Error("Forget kept the key")
	}
}
