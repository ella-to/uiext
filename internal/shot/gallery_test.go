package shot

import (
	"os"
	"testing"
	"time"

	"gioui.org/layout"

	"ella.to/uiext/examples/gallery/gallery"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/sheet"
)

// TestGallery renders the gallery app's screens; with SHOT_DIR set to
// docs/images these are the documentation's screenshots.
func TestGallery(t *testing.T) {
	dir := os.Getenv("SHOT_DIR")
	if dir == "" {
		t.Skip("set SHOT_DIR to render")
	}
	phone := layoutx.SafeArea{Top: 47, Bottom: 34}
	for _, c := range []struct {
		name                    string
		style, appearance, lang string
		w, h                    int
		safe                    layoutx.SafeArea
		setup                   func(g *gallery.App, now time.Time)
	}{
		{"phone-aurora-dark", "aurora", "dark", "en", 390, 800, phone, nil},
		{"phone-paper-light", "paper", "light", "en", 390, 800, phone, nil},
		{"phone-section-buttons", "paper", "light", "en", 390, 800, phone, func(g *gallery.App, _ time.Time) { g.OpenSection(0) }},
		{"phone-section-chat-fa", "aurora", "dark", "fa", 390, 800, phone, func(g *gallery.App, _ time.Time) { g.OpenSection(7) }},
		{"phone-rtl-fa", "paper", "dark", "fa", 390, 800, phone, nil},
		{"phone-sheet", "paper", "light", "en", 390, 800, phone, func(g *gallery.App, now time.Time) { g.Select(1); g.OpenSheet(now, sheet.Bottom) }},
		{"phone-settings", "aurora", "light", "en", 390, 800, phone, func(g *gallery.App, _ time.Time) { g.Select(2) }},
		{"tablet-aurora-dark", "aurora", "dark", "en", 1024, 700, layoutx.SafeArea{Top: 24, Bottom: 20}, func(g *gallery.App, _ time.Time) { g.OpenSection(2) }},
		{"desktop-paper-light", "paper", "light", "en", 1280, 760, layoutx.SafeArea{}, func(g *gallery.App, _ time.Time) { g.OpenSection(3) }},
	} {
		g := gallery.New(false)
		g.Configure(c.style, c.appearance, c.lang)
		steps := []time.Duration{0, 0, time.Second, time.Second}
		img, err := renderFrames(c.w, c.h, 1.5, steps, func(i int, gtx layout.Context) {
			if i == 1 && c.setup != nil {
				c.setup(g, gtx.Now)
			}
			g.Layout(gtx, c.safe)
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := Save(dir+"/"+c.name+".png", img); err != nil {
			t.Fatal(err)
		}
	}
}
