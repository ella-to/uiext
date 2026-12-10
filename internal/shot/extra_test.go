package shot

import (
	"os"
	"testing"
	"time"

	"gioui.org/layout"

	"ella.to/uiext/draw"
	"ella.to/uiext/effect"
	"ella.to/uiext/icon"
	"ella.to/uiext/kit"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/qr"
	"ella.to/uiext/toast"
)

func TestExtras(t *testing.T) {
	dir := os.Getenv("SHOT_DIR")
	if dir == "" {
		t.Skip("set SHOT_DIR to render")
	}
	for _, look := range []string{"aurora-dark", "paper-light"} {
		th := themes()[look]
		m, err := qr.Encode("https://example.com/add#5f3a9c0e1b7d", qr.Q)
		if err != nil {
			t.Fatal(err)
		}
		var ts toast.Toaster
		var fx effect.Store
		img, err := renderFrames(390, 760, 2, []time.Duration{0, 400 * time.Millisecond}, func(i int, gtx layout.Context) {
			gtx = th.Frame(gtx)
			if i == 0 {
				ts.Push(gtx.Now, toast.Message{Text: "Copied to the clipboard", Kind: toast.Success, Action: "Undo"})
				fx.Start("m1")
			}
			draw.FillAll(gtx, th.Palette.Background)
			layoutx.Inset{Top: 60, Start: 20, End: 20}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layoutx.VStack(gtx, 18,
					func(gtx layout.Context) layout.Dimensions {
						return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							s := qr.New(m)
							s.Size, s.Rounded = 220, true
							mark := kit.Logo(th, icon.Shield)
							mark.Size, mark.Glow = 40, false
							s.Mark = mark.Layout
							return s.Layout(gtx)
						})
					},
					func(gtx layout.Context) layout.Dimensions {
						// A message decrypting, part way.
						b := kit.Bubble(th, true)
						p := fx.Progress(gtx, "m1", 1200*time.Millisecond)
						text := effect.Reveal("The engine runs! Come and see it.", p, "m1", gtx.Now)
						return b.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							call, d := draw.Record(gtx, b.Text(text))
							call.Add(gtx.Ops)
							return d
						})
					},
					func(gtx layout.Context) layout.Dimensions {
						sk := effect.Skeleton{Color: th.Palette.Field, Sheen: draw.Alpha(th.Palette.Card, 160), Radius: 8}
						return layoutx.VStack(gtx, 8,
							func(gtx layout.Context) layout.Dimensions { return sk.Layout(gtx, 0, 16) },
							func(gtx layout.Context) layout.Dimensions { return sk.Layout(gtx, 220, 16) },
							func(gtx layout.Context) layout.Dimensions { return sk.Layout(gtx, 140, 16) },
						)
					},
				)
			})
			ts.Layout(gtx, th, 34)
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := Save(dir+"/extras-"+look+".png", img); err != nil {
			t.Fatal(err)
		}
	}
}
