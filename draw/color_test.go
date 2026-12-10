package draw

import (
	"image"
	"image/color"
	"testing"
)

func TestHex(t *testing.T) {
	for in, want := range map[string]color.NRGBA{
		"#fff":      {255, 255, 255, 255},
		"7c6cff":    {0x7c, 0x6c, 0xff, 255},
		"#11223344": {0x11, 0x22, 0x33, 0x44},
	} {
		got, ok := Hex(in)
		if !ok || got != want {
			t.Errorf("Hex(%q) = %v, %v; want %v", in, got, ok, want)
		}
	}
	if _, ok := Hex("#12"); ok {
		t.Error("Hex accepted a short string")
	}
	if _, ok := Hex("zzzzzz"); ok {
		t.Error("Hex accepted non-hex digits")
	}
}

func TestMix(t *testing.T) {
	a, b := RGB(0x000000), RGB(0xffffff)
	if got := Mix(a, b, 0); got != a {
		t.Errorf("Mix(0) = %v", got)
	}
	if got := Mix(a, b, 1); got != b {
		t.Errorf("Mix(1) = %v", got)
	}
	if got := Mix(a, b, .5); got.R != 128 {
		t.Errorf("Mix(.5).R = %d, want 128", got.R)
	}
	if got := Mix(a, b, 7); got != b {
		t.Errorf("Mix clamps t: got %v", got)
	}
}

func TestIsDark(t *testing.T) {
	if !IsDark(RGB(0x0b0d14)) || IsDark(RGB(0xf2eee3)) {
		t.Error("IsDark misjudges near-black or near-white")
	}
	if !IsDark(RGB(0x1d4ed8)) {
		t.Error("a deep blue should take white text")
	}
}

func TestCornersClamp(t *testing.T) {
	rr := RRect(Rect(image.Pt(40, 10)), Uniform(100))
	if rr.NW != 5 || rr.SE != 5 {
		t.Errorf("radii not clamped to a stadium: %+v", rr)
	}
	if m := (Corners{NW: 1, NE: 2, SE: 3, SW: 4}).Mirror(); m != (Corners{NW: 2, NE: 1, SE: 4, SW: 3}) {
		t.Errorf("Mirror = %+v", m)
	}
}
