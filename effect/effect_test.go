package effect

import (
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
)

func TestScramble(t *testing.T) {
	s := Scramble("hello world", 3, "id", 1)
	r := []rune(s)
	if string(r[:3]) != "hel" || r[5] != ' ' || len(r) != 11 {
		t.Errorf("Scramble = %q", s)
	}
	if Scramble("hello world", 3, "id", 1) != s {
		t.Error("not stable for the same frame")
	}
	if Reveal("abc", 1, "x", time.Now()) != "abc" {
		t.Error("full progress reveals the text")
	}
}

func TestStore(t *testing.T) {
	var s Store
	t0 := time.Unix(10, 0)
	gtx := layout.Context{Ops: new(op.Ops), Now: t0}
	if p := s.Progress(gtx, "x", time.Second); p != 1 {
		t.Error("no effect: progress 1")
	}
	s.Start("x")
	if p := s.Progress(gtx, "x", time.Second); p != 0 {
		t.Errorf("starts at 0, got %v", p)
	}
	gtx.Now = t0.Add(500 * time.Millisecond)
	if p := s.Progress(gtx, "x", time.Second); p < .4 || p > .6 {
		t.Errorf("halfway %v", p)
	}
	gtx.Now = t0.Add(2 * time.Second)
	s.Progress(gtx, "x", time.Second)
	if s.Has("x") {
		t.Error("a finished effect is forgotten")
	}
}
