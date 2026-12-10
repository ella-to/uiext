package toast

import (
	"image"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"ella.to/uiext/theme"
)

func frame(t *Toaster, th *theme.Theme, now time.Time) layout.Dimensions {
	gtx := layout.Context{
		Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(400, 800)), Now: now,
	}
	return t.Layout(gtx, th, 0)
}

func TestQueue(t *testing.T) {
	th := theme.New(theme.AuroraLight())
	var ts Toaster
	now := time.Unix(100, 0)
	ts.Show(now, "one", Info)
	ts.Show(now, "two", Error)
	if d := frame(&ts, th, now); d.Size.X == 0 {
		t.Fatal("first toast not drawn")
	}
	if ts.cur.Text != "one" {
		t.Errorf("showing %q first", ts.cur.Text)
	}
	now = now.Add(3 * time.Second)
	frame(&ts, th, now)
	if ts.cur == nil || ts.cur.Text != "two" {
		t.Fatal("second toast did not follow")
	}
	now = now.Add(3 * time.Second)
	frame(&ts, th, now)
	if ts.Showing() {
		t.Error("toasts did not end")
	}
}

func TestReplaceAndDismiss(t *testing.T) {
	var ts Toaster
	now := time.Unix(100, 0)
	ts.Show(now, "one", Info)
	ts.Show(now, "two", Info)
	ts.Replace(now, Message{Text: "now"})
	if ts.cur.Text != "now" || len(ts.queue) != 0 {
		t.Error("Replace did not clear the queue")
	}
	ts.Dismiss(now)
	if ts.until.After(now.Add(time.Second)) {
		t.Error("Dismiss did not shorten the toast")
	}
}
