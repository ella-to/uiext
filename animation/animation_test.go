package animation

import (
	"image"
	"image/color"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
)

func ctx(now time.Time) layout.Context {
	return layout.Context{Ops: new(op.Ops), Now: now}
}

func TestCurvesEndpoints(t *testing.T) {
	for name, c := range map[string]Curve{"linear": Linear, "out": EaseOut, "quint": EaseOutQuint, "inout": EaseInOut, "in": EaseIn, "overshoot": Overshoot} {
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

func TestSpringSettles(t *testing.T) {
	t0 := time.Unix(1000, 0)
	var s Spring
	s.Animate(ctx(t0), 0)
	var x float32
	for i := 1; i <= 120; i++ { // two seconds at 60 frames a second
		x = s.Animate(ctx(t0.Add(time.Duration(i)*time.Second/60)), 100)
	}
	if x != 100 || s.Moving() {
		t.Errorf("spring did not settle: %v (moving %v)", x, s.Moving())
	}
	// A fling away from the target still comes back.
	s.Fling(-2000)
	t1 := t0.Add(3 * time.Second)
	s.Animate(ctx(t1), 100)
	low := float32(100)
	for i := 1; i <= 180; i++ {
		x = s.Animate(ctx(t1.Add(time.Duration(i)*time.Second/60)), 100)
		low = min(low, x)
	}
	if low >= 100 || x != 100 {
		t.Errorf("fling: lowest %v, final %v", low, x)
	}
}

func TestAnimationRepeatReverseDelay(t *testing.T) {
	t0 := time.Unix(1000, 0)
	a := Animation{Duration: time.Second, Delay: time.Second, Repeat: 1, Reverse: true, Curve: Linear}
	a.Start(t0)
	at := func(d time.Duration) float32 { return a.Value(ctx(t0.Add(d))) }
	if v := at(500 * time.Millisecond); v != 0 {
		t.Errorf("during the delay: %v", v)
	}
	if v := at(1500 * time.Millisecond); v < .49 || v > .51 {
		t.Errorf("halfway through the first run: %v", v)
	}
	if v := at(2250 * time.Millisecond); v < .74 || v > .76 {
		t.Errorf("a quarter into the reversed run: %v, want .75", v)
	}
	if v := at(5 * time.Second); v != 0 || a.Running() || !a.Finished() {
		t.Errorf("after a forward and a reversed run: %v running=%v", v, a.Running())
	}
	f := Animation{Duration: time.Second, Repeat: Forever}
	f.Start(t0)
	f.Value(ctx(t0.Add(time.Hour)))
	if !f.Running() {
		t.Error("a forever animation stopped")
	}
}

func TestKeyframesAndGlide(t *testing.T) {
	k := Keyframes{{At: 0, Value: 0}, {At: .5, Value: 10}, {At: 1, Value: 0}}
	if k.At(.25) != 5 || k.At(.5) != 10 || k.At(1) != 0 || k.At(2) != 0 {
		t.Errorf("keyframes: %v %v %v", k.At(.25), k.At(.5), k.At(1))
	}
	t0 := time.Unix(1000, 0)
	g := Glide[color.NRGBA]{Lerp: LerpColor, Curve: Linear}
	g.Animate(ctx(t0), color.NRGBA{A: 255}, Quick)
	g.Animate(ctx(t0), color.NRGBA{R: 200, A: 255}, Quick)
	if c := g.Animate(ctx(t0.Add(Quick/2)), color.NRGBA{R: 200, A: 255}, Quick); c.R != 100 {
		t.Errorf("glide halfway: %v", c)
	}
}

func TestSwitcher(t *testing.T) {
	t0 := time.Unix(1000, 0)
	var s Switcher
	s.Kind = SlideForward
	w := func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: gtx.Constraints.Max} }
	frame := func(now time.Time, key int) {
		gtx := ctx(now)
		gtx.Constraints = layout.Exact(image.Pt(100, 50))
		s.Layout(gtx, key, w)
	}
	frame(t0, 1)
	frame(t0.Add(time.Millisecond), 2)
	if !s.hasOut {
		t.Fatal("a new key did not start a transition")
	}
	frame(t0.Add(time.Second), 2)
	if s.hasOut {
		t.Error("the transition did not end")
	}
}
