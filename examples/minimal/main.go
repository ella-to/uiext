// Command minimal is the smallest useful uiext app: a themed screen with
// a field, a switch and a button that shows a toast. It is the program
// docs/getting-started.md walks through.
//
//	go run ./examples/minimal
package main

import (
	"log"
	"os"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"

	"ella.to/uiext/draw"
	"ella.to/uiext/fonts"
	"ella.to/uiext/fonts/instrumentserif"
	"ella.to/uiext/fonts/inter"
	"ella.to/uiext/fonts/jetbrainsmono"
	"ella.to/uiext/icon"
	"ella.to/uiext/kit"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
	"ella.to/uiext/toast"
)

type (
	C = layout.Context
	D = layout.Dimensions
)

// screen is the app's state: Gio's own widget state, nothing more.
type screen struct {
	name   widget.Editor
	notify widget.Bool
	save   widget.Clickable
	list   layout.List
	toasts toast.Toaster
}

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("uiext"))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	// A look, with the fonts it names embedded so it draws the same
	// everywhere.
	th := theme.New(theme.PaperLight(), theme.WithFonts(
		fonts.Join(inter.Collection(), instrumentserif.Collection(), jetbrainsmono.Collection())...))
	s := &screen{}
	s.name.SingleLine = true
	s.list.Axis = layout.Vertical
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := th.Frame(app.NewContext(&ops, e)) // the theme's language and direction
			safe := layoutx.SafeArea{Top: e.Insets.Top, Bottom: e.Insets.Bottom}
			s.layout(gtx, th, safe)
			e.Frame(gtx.Ops)
		}
	}
}

func (s *screen) layout(gtx C, th *theme.Theme, safe layoutx.SafeArea) D {
	if s.save.Clicked(gtx) {
		s.toasts.Show(gtx.Now, th.Tf("Saved %s", s.name.Text()), toast.Success)
	}
	draw.FillAll(gtx, th.Palette.Background)
	s.list.Layout(gtx, 1, func(gtx C, _ int) D {
		return layoutx.Inset{Top: safe.Top + 32, Bottom: safe.Bottom + 24, Start: 20, End: 20}.Layout(gtx, func(gtx C) D {
			return layoutx.MaxWidth(gtx, 480, func(gtx C) D {
				save := kit.Button(th, &s.save, "Save")
				save.Icon, save.FullWidth = icon.Check, true
				return layoutx.VStack(gtx, 16,
					th.Label(th.Type.Display, "Profile").Layout,
					kit.Field(th, &s.name, "Name", "Ada Lovelace").Layout,
					func(gtx C) D {
						return kit.Group(th).Layout(gtx,
							kit.ToggleRow(th, &s.notify, "Notifications", "A banner for each new message").Layout)
					},
					save.Layout,
				)
			})
		})
	})
	s.toasts.Layout(gtx, th, safe.Bottom)
	return D{Size: gtx.Constraints.Max}
}
