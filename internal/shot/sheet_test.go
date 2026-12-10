package shot

import (
	"os"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/widget"

	"ella.to/uiext/draw"
	"ella.to/uiext/examples/gallery/showcase"
	"ella.to/uiext/kit"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/sheet"
	"ella.to/uiext/theme"
)

func TestSheets(t *testing.T) {
	dir := os.Getenv("SHOT_DIR")
	if dir == "" {
		t.Skip("set SHOT_DIR to render")
	}
	ths := themes()
	cases := []struct {
		name string
		look string
		pres sheet.Presentation
		hdr  sheet.HeaderStyle
		w, h int
	}{
		{"bottom", "paper-light", sheet.Bottom, sheet.HeaderLeading, 390, 760},
		{"card", "aurora-dark", sheet.Card, sheet.HeaderCentered, 390, 760},
		{"full", "aurora-light", sheet.Full, sheet.HeaderLeading, 390, 760},
		{"dialog", "paper-dark", sheet.Dialog, sheet.HeaderLeading, 900, 640},
	}
	for _, c := range cases {
		th := ths[c.look]
		var st showcase.State
		var s sheet.Sheet
		var name, email widget.Editor
		var save widget.Clickable
		s.Presentation, s.Header, s.Title = c.pres, c.hdr, "New contact"
		safe := layoutx.SafeArea{Top: 47, Bottom: 34}
		img, err := Render(c.w, c.h, 2, func(gtx layout.Context) layout.Dimensions {
			gtx = th.Frame(gtx)
			s.Open(gtx.Now.Add(-time.Second))
			screen := func(gtx layout.Context) layout.Dimensions {
				draw.FillAll(gtx, th.Palette.Background)
				return safe.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return showcase.SectionLayout(gtx, th, &st, showcase.Sections[5])
				})
			}
			s.Behind(gtx, safe, screen)
			b := kit.Button(th, &save, "Save")
			b.FullWidth = true
			return s.Layout(gtx, th, safe,
				kit.Field(th, &name, "Name", "Ada Lovelace").Layout,
				layoutx.VGap(14),
				kit.Field(th, &email, "Email", "ada@example.com").Layout,
				layoutx.VGap(20),
				b.Layout,
			)
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := Save(dir+"/sheet-"+c.name+".png", img); err != nil {
			t.Fatal(err)
		}
	}
	_ = theme.Sans
}
