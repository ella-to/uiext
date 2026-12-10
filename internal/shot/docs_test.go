package shot

import (
	"image"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"

	"ella.to/uiext/draw"
	"ella.to/uiext/examples/gallery/gallery"
	"ella.to/uiext/examples/gallery/showcase"
	"ella.to/uiext/icon"
	"ella.to/uiext/kit"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/nav"
	"ella.to/uiext/sheet"
	"ella.to/uiext/theme"
)

// TestDocs renders the documentation's screenshots into docs/images:
//
//	UIEXT_DOCS=1 go test ./internal/shot -run TestDocs
func TestDocs(t *testing.T) {
	if os.Getenv("UIEXT_DOCS") == "" {
		t.Skip("set UIEXT_DOCS=1 to render the documentation's screenshots")
	}
	dir := filepath.Join("..", "..", "docs", "images")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	ths := themes()
	looks := []string{"aurora-dark", "aurora-light", "paper-light", "paper-dark"}
	heights := map[string]int{"Buttons": 380, "Fields": 420, "Toggles": 480, "Identity": 230, "Progress": 180, "Lists": 430, "Feedback": 610, "Chat": 390}
	// Each component section in the four looks, side by side.
	for _, sec := range showcase.Sections {
		const colW = 380
		h := heights[sec.Title]
		states := make([]showcase.State, len(looks))
		img, err := Render(colW*len(looks), h, 1.25, func(gtx layout.Context) layout.Dimensions {
			cw := gtx.Dp(colW)
			for i, name := range looks {
				th := ths[name]
				func() {
					defer op.Offset(image.Pt(i*cw, 0)).Push(gtx.Ops).Pop()
					cg := th.Frame(gtx)
					cg.Constraints = layout.Exact(image.Pt(cw, gtx.Constraints.Max.Y))
					defer clip.Rect{Max: cg.Constraints.Max}.Push(gtx.Ops).Pop()
					draw.FillAll(cg, th.Palette.Background)
					layoutx.Inset{Start: 18, End: 18}.Layout(cg, func(gtx layout.Context) layout.Dimensions {
						return showcase.SectionLayout(gtx, th, &states[i], sec)
					})
				}()
			}
			return layout.Dimensions{Size: gtx.Constraints.Max}
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := Save(filepath.Join(dir, "kit-"+strings.ToLower(sec.Title)+".png"), img); err != nil {
			t.Fatal(err)
		}
	}

	// Screens of the gallery app.
	phone := layoutx.SafeArea{Top: 47, Bottom: 34}
	for _, c := range []struct {
		name                    string
		style, appearance, lang string
		w, h                    int
		safe                    layoutx.SafeArea
		setup                   func(g *gallery.App, now time.Time)
	}{
		{"app-aurora-dark", "aurora", "dark", "en", 390, 800, phone, nil},
		{"app-paper-light", "paper", "light", "en", 390, 800, phone, nil},
		{"app-rtl", "paper", "dark", "fa", 390, 800, phone, nil},
		{"app-sheet", "paper", "light", "en", 390, 800, phone, func(g *gallery.App, now time.Time) { g.Select(1); g.OpenSheet(now, sheet.Bottom) }},
		{"app-card-sheet", "aurora", "dark", "en", 390, 800, phone, func(g *gallery.App, now time.Time) { g.Select(1); g.OpenSheet(now, sheet.Card) }},
		{"app-detents", "paper", "light", "en", 390, 800, phone, func(g *gallery.App, now time.Time) { g.Select(1); g.OpenPlaces(now) }},
		{"app-settings", "aurora", "light", "en", 390, 800, phone, func(g *gallery.App, _ time.Time) { g.Select(2) }},
		{"app-tablet", "aurora", "dark", "en", 1024, 680, layoutx.SafeArea{Top: 24, Bottom: 20}, func(g *gallery.App, _ time.Time) { g.OpenSection(2) }},
		{"app-desktop", "paper", "light", "en", 1200, 720, layoutx.SafeArea{}, func(g *gallery.App, _ time.Time) { g.OpenSection(5) }},
	} {
		g := gallery.New(false)
		g.Configure(c.style, c.appearance, c.lang)
		img, err := renderFrames(c.w, c.h, 1.25, []time.Duration{0, 0, time.Second, time.Second}, func(i int, gtx layout.Context) {
			if i == 1 && c.setup != nil {
				c.setup(g, gtx.Now)
			}
			g.Layout(gtx, c.safe)
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := Save(filepath.Join(dir, c.name+".png"), img); err != nil {
			t.Fatal(err)
		}
	}
	docsIcons(t, dir, ths["aurora-light"])
	docsLargeTitle(t, dir, ths["paper-light"])
	docsDialog(t, dir, ths["paper-dark"])
}

// docsIcons renders every built-in icon with its name.
func docsIcons(t *testing.T, dir string, th *theme.Theme) {
	names := make([]string, 0, len(icon.Builtin))
	for n := range icon.Builtin {
		names = append(names, n)
	}
	sort.Strings(names)
	const cols, cw, ch = 9, 108, 74
	rows := (len(names) + cols - 1) / cols
	img, err := Render(cols*cw, rows*ch+16, 1.25, func(gtx layout.Context) layout.Dimensions {
		gtx = th.Frame(gtx)
		draw.FillAll(gtx, th.Palette.Surface)
		for i, n := range names {
			func() {
				x, y := (i%cols)*gtx.Dp(cw), (i/cols)*gtx.Dp(ch)+gtx.Dp(8)
				defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
				cg := gtx
				cg.Constraints = layout.Exact(image.Pt(gtx.Dp(cw), gtx.Dp(ch)))
				layout.Center.Layout(cg, func(gtx layout.Context) layout.Dimensions {
					return layoutx.Centered(gtx,
						icon.Widget(icon.Builtin[n], 26, th.Palette.Text),
						layoutx.VGap(8),
						th.Text(th.Type.Caption.WithSize(11), n).In(th.Palette.Muted).Layout,
					)
				})
			}()
		}
		return layout.Dimensions{Size: gtx.Constraints.Max}
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(filepath.Join(dir, "icons.png"), img); err != nil {
		t.Fatal(err)
	}
}

// docsLargeTitle renders a large title at rest and scrolled under its bar.
func docsLargeTitle(t *testing.T, dir string, th *theme.Theme) {
	var back widget.Clickable
	for _, scrolled := range []int{0, 200} {
		var st showcase.State
		lt := nav.LargeTitle{Title: "Settings", SafeTop: 47, Back: &back, BackLabel: "Back"}
		img, err := Render(390, 470, 1.25, func(gtx layout.Context) layout.Dimensions {
			gtx = th.Frame(gtx)
			draw.FillAll(gtx, th.Palette.Background)
			func() {
				gtx := gtx
				gtx.Constraints.Max.Y = 1 << 20 // a list's unbounded height
				gtx.Constraints.Min.Y = 0
				if scrolled > 0 {
					// The page has scrolled: the title is under the bar.
					defer op.Offset(image.Pt(0, -gtx.Dp(150))).Push(gtx.Ops).Pop()
				}
				layoutx.Stretch(gtx,
					lt.TitleWidget(th, scrolled),
					func(gtx layout.Context) layout.Dimensions {
						return layoutx.Inset{Start: 20, End: 20}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return showcase.SectionLayout(gtx, th, &st, showcase.Sections[5])
						})
					},
				)
			}()
			return lt.Bar(gtx, th, scrolled)
		})
		if err != nil {
			t.Fatal(err)
		}
		name := "largetitle-rest.png"
		if scrolled > 0 {
			name = "largetitle-scrolled.png"
		}
		if err := Save(filepath.Join(dir, name), img); err != nil {
			t.Fatal(err)
		}
	}
}

// docsDialog renders a sheet presented as a dialog on a wide window.
func docsDialog(t *testing.T, dir string, th *theme.Theme) {
	var st showcase.State
	var s sheet.Sheet
	var name, email widget.Editor
	var save widget.Clickable
	s.Presentation, s.Title = sheet.Dialog, "New contact"
	img, err := Render(900, 600, 1, func(gtx layout.Context) layout.Dimensions {
		gtx = th.Frame(gtx)
		s.Open(gtx.Now.Add(-time.Second))
		s.Behind(gtx, layoutx.SafeArea{}, func(gtx layout.Context) layout.Dimensions {
			draw.FillAll(gtx, th.Palette.Background)
			return layoutx.Inset{Top: 20, Start: 24, End: 24}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return showcase.SectionLayout(gtx, th, &st, showcase.Sections[5])
			})
		})
		b := kit.Button(th, &save, "Save")
		b.FullWidth = true
		return s.Layout(gtx, th, layoutx.SafeArea{},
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
	if err := Save(filepath.Join(dir, "sheet-dialog.png"), img); err != nil {
		t.Fatal(err)
	}
}
