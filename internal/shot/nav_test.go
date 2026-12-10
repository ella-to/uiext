package shot

import (
	"os"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/widget"

	"ella.to/uiext/draw"
	"ella.to/uiext/examples/gallery/showcase"
	"ella.to/uiext/icon"
	"ella.to/uiext/kit"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/nav"
)

func TestNav(t *testing.T) {
	dir := os.Getenv("SHOT_DIR")
	if dir == "" {
		t.Skip("set SHOT_DIR to render")
	}
	ths := themes()
	var add, back widget.Clickable
	tabs := &nav.Tabs{Items: []nav.Item{
		{Icon: icon.Clock, Label: "Codes", Badge: 3}, {Icon: icon.Vault, Label: "Secrets"},
		{Icon: icon.Users, Label: "Shared", Dot: true}, {Icon: icon.Settings, Label: "Settings"},
	}, Action: &add}
	safe := layoutx.SafeArea{Top: 47, Bottom: 34}
	for _, c := range []struct {
		name, look string
		w, h       int
	}{
		{"compact", "paper-light", 390, 760}, {"medium", "aurora-dark", 760, 560}, {"expanded", "paper-dark", 1100, 680},
	} {
		th := ths[c.look]
		var st showcase.State
		sc := nav.Scaffold{Tabs: tabs, ActionIcon: icon.Plus, Brand: kit.Logo(th, icon.Shield).Layout}
		add2 := kit.Button(th, &add, "Add")
		add2.Icon, add2.FullWidth = icon.Plus, true
		sc.SidebarAction = add2.Layout
		img, err := Render(c.w, c.h, 2, func(gtx layout.Context) layout.Dimensions {
			gtx = th.Frame(gtx)
			return sc.Layout(gtx, th, safe, func(gtx layout.Context, in layoutx.SafeArea) layout.Dimensions {
				return in.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layoutx.Inset{Start: 20, End: 20}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return showcase.SectionLayout(gtx, th, &st, showcase.Sections[5])
					})
				})
			})
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := Save(dir+"/nav-"+c.name+".png", img); err != nil {
			t.Fatal(err)
		}
	}

	// A large title, at rest and scrolled under its bar.
	for _, scrolled := range []int{0, 200} {
		th := ths["paper-light"]
		var st showcase.State
		lt := nav.LargeTitle{Title: "Settings", SafeTop: 47, Back: &back, BackLabel: "Back"}
		img, err := Render(390, 500, 2, func(gtx layout.Context) layout.Dimensions {
			gtx = th.Frame(gtx)
			draw.FillAll(gtx, th.Palette.Background)
			func() {
				layoutx.Inset{}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layoutx.Stretch(gtx,
						func(gtx layout.Context) layout.Dimensions {
							if scrolled > 0 {
								return layout.Dimensions{Size: gtx.Constraints.Max}
							}
							return lt.TitleWidget(th, scrolled)(gtx)
						},
						func(gtx layout.Context) layout.Dimensions {
							return layoutx.Inset{Start: 20, End: 20}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return showcase.SectionLayout(gtx, th, &st, showcase.Sections[5])
							})
						},
					)
				})
			}()
			return lt.Bar(gtx, th, scrolled)
		})
		if err != nil {
			t.Fatal(err)
		}
		name := "rest"
		if scrolled > 0 {
			name = "scrolled"
		}
		if err := Save(dir+"/largetitle-"+name+".png", img); err != nil {
			t.Fatal(err)
		}
	}

	// A push, halfway.
	th := ths["aurora-dark"]
	var stack nav.Stack
	var st showcase.State
	page := func(i int) nav.Page {
		return nav.PageFunc(func(gtx layout.Context) layout.Dimensions {
			draw.FillAll(gtx, th.Palette.Background)
			return safe.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layoutx.Inset{Start: 20, End: 20}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return showcase.SectionLayout(gtx, th, &st, showcase.Sections[i])
				})
			})
		})
	}
	stack.Reset(page(5))
	img, err := renderFrames(390, 760, 2, []time.Duration{0, 0, 180 * time.Millisecond}, func(i int, gtx layout.Context) {
		gtx = th.Frame(gtx)
		if i == 1 {
			stack.Push(page(7))
		}
		stack.Layout(gtx)
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(dir+"/stack-push.png", img); err != nil {
		t.Fatal(err)
	}
}
