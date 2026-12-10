// Command gallery shows every uiext component in a running Gio app: the
// adaptive scaffold (resize the window to see the tab bar become a rail,
// then a sidebar), a component catalogue on a navigation stack (swipe
// back from the edge), sheets and toasts, and live switching of look,
// appearance and language (Persian lays the whole app out right to left).
//
//	go run ./examples/gallery
package main

import (
	"log"
	"os"

	"gioui.org/app"
	"gioui.org/op"
	"gioui.org/unit"

	"ella.to/uiext/examples/gallery/gallery"
	"ella.to/uiext/layoutx"
)

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("uiext gallery"), app.Size(unit.Dp(420), unit.Dp(820)))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	g := gallery.New(false)
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			safe := layoutx.SafeArea{Top: e.Insets.Top, Bottom: e.Insets.Bottom, Left: e.Insets.Left, Right: e.Insets.Right}
			g.Layout(gtx, safe)
			e.Frame(gtx.Ops)
		}
	}
}
