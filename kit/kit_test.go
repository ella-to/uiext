package kit

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"

	"ella.to/uiext/animation"
	"ella.to/uiext/i18n"
	"ella.to/uiext/icon"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

func TestInitials(t *testing.T) {
	for in, want := range map[string]string{
		"Ada Lovelace": "AL", "grace": "G", "  ": "?", "jean-luc picard": "JP", "علی نجفی": "عن",
	} {
		if got := Initials(in); got != want {
			t.Errorf("Initials(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEmojiSpaces(t *testing.T) {
	if got := EmojiSpaces("hi 🎉 there"); got != "hi 🎉 there" {
		t.Errorf("EmojiSpaces = %q", got)
	}
	if s := "plain text"; EmojiSpaces(s) != s {
		t.Error("text without emoji changed")
	}
}

// rig lays a widget out frame after frame with a router, so taps reach
// it.
type rig struct {
	r   input.Router
	now time.Time
	dir system.TextDirection
}

func (g *rig) frame(w layout.Widget) layout.Dimensions {
	gtx := layout.Context{
		Ops:         new(op.Ops),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Constraints{Max: image.Pt(400, 400)},
		Now:         g.now,
		Source:      g.r.Source(),
		Locale:      system.Locale{Direction: g.dir},
	}
	d := w(gtx)
	g.r.Frame(gtx.Ops)
	return d
}

func (g *rig) tap(x, y float32) {
	g.now = g.now.Add(50 * time.Millisecond)
	p := f32.Pt(x, y)
	g.r.Queue(
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: p},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: p},
	)
}

func TestButtonClicks(t *testing.T) {
	th := theme.New(theme.AuroraDark())
	var c widget.Clickable
	g := &rig{now: time.Unix(10, 0)}
	b := Button(th, &c, "Save")
	b.Icon = icon.Check
	d := g.frame(b.Layout)
	if d.Size.Y != 46 {
		t.Errorf("button height %d, want the control height 46", d.Size.Y)
	}
	g.tap(10, 10)
	clicked := false
	g.frame(func(gtx layout.Context) layout.Dimensions {
		clicked = c.Clicked(gtx)
		return b.Layout(gtx)
	})
	if !clicked {
		t.Error("tap did not click")
	}
}

func TestSwitchToggles(t *testing.T) {
	th := theme.New(theme.PaperLight())
	var b widget.Bool
	g := &rig{now: time.Unix(10, 0)}
	g.frame(Switch(th, &b).Layout)
	g.tap(10, 10)
	g.frame(Switch(th, &b).Layout)
	if !b.Value {
		t.Error("tap did not switch on")
	}
}

// A row for a value kept elsewhere reports taps and leaves the value to
// its owner; two such switches move on their own.
func TestToggleRowFor(t *testing.T) {
	th := theme.New(theme.PaperLight())
	var c, other widget.Clickable
	on := false
	g := &rig{now: time.Unix(10, 0)}
	row := func(gtx layout.Context) layout.Dimensions {
		if c.Clicked(gtx) {
			on = !on
		}
		return layoutx.Column(gtx,
			ToggleRowFor(th, &c, on, "Wi-Fi", "").Layout,
			ToggleRowFor(th, &other, false, "Bluetooth", "").Layout)
	}
	g.frame(row)
	g.tap(10, 10)
	g.frame(row)
	if !on {
		t.Fatal("a tap on the row did not report")
	}
	g.now = g.now.Add(20 * time.Millisecond)
	g.frame(row)
	if th.Anim.Value(&c).Animate(layout.Context{Now: g.now}, 1, animation.Quick) == 0 {
		t.Error("the switch did not start moving")
	}
	if v := th.Anim.Value(&other).Animate(layout.Context{Now: g.now}, 0, animation.Quick); v != 0 {
		t.Errorf("the other switch moved to %v", v)
	}
}

func TestSegmentedPicksInReadingOrder(t *testing.T) {
	th := theme.New(theme.AuroraLight())
	var e widget.Enum
	segs := []Segment{{Key: "a", Label: "A"}, {Key: "b", Label: "B"}}
	g := &rig{now: time.Unix(10, 0), dir: system.RTL}
	g.frame(Segmented(th, &e, segs...).Layout)
	g.frame(Segmented(th, &e, segs...).Layout) // Enum registers its keys' input from the second frame
	if e.Value != "a" {
		t.Fatalf("default value %q, want the first key", e.Value)
	}
	// Right to left, the first segment is on the right: tap the left half.
	g.tap(50, 10)
	g.frame(Segmented(th, &e, segs...).Layout)
	if e.Value != "b" {
		t.Errorf("RTL tap on the left picked %q, want b", e.Value)
	}
}

// A segmented control for a choice kept elsewhere reports the tapped
// segment.
func TestSegmentedFor(t *testing.T) {
	th := theme.New(theme.AuroraLight())
	clicks := make([]widget.Clickable, 3)
	sel := 0
	segs := []Segment{{Label: "System"}, {Label: "Light"}, {Label: "Dark"}}
	frame := func(gtx layout.Context) layout.Dimensions {
		for i := range clicks {
			if clicks[i].Clicked(gtx) {
				sel = i
			}
		}
		gtx.Constraints.Max.X = 300
		return SegmentedFor(th, clicks, sel, segs...).Layout(gtx)
	}
	g := &rig{now: time.Unix(10, 0)}
	g.frame(frame)
	g.tap(250, 10)
	g.frame(frame)
	if sel != 2 {
		t.Errorf("tap on the last segment chose %d", sel)
	}
}

func TestTranslatedLabels(t *testing.T) {
	fa := i18n.New("fa", "فارسی", true, map[string]string{"Save": "ذخیره"})
	th := theme.New(theme.AuroraDark(), theme.WithLanguage(fa))
	var c widget.Clickable
	if Button(th, &c, "Save").Label != "ذخیره" {
		t.Error("button label not translated")
	}
	if r := ListRow(th, nil, "Save", ""); r.Title != "Save" {
		t.Error("list row content must not be translated")
	}
}

func TestCountDigits(t *testing.T) {
	fa := i18n.New("fa", "فارسی", true, nil)
	fa.NativeDigits = []rune("۰۱۲۳۴۵۶۷۸۹")
	th := theme.New(theme.AuroraDark(), theme.WithLanguage(fa))
	g := &rig{now: time.Unix(10, 0)}
	if d := g.frame(Count(th, 0).Layout); d.Size != (image.Point{}) {
		t.Error("a zero count draws nothing")
	}
	if d := g.frame(Count(th, 7).Layout); d.Size.X < 20 || d.Size.Y < 20 {
		t.Errorf("count size %v, want at least 20x20", d.Size)
	}
}
