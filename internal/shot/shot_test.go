package shot

import (
	"image/color"
	"os"
	"testing"

	"gioui.org/layout"

	"ella.to/uiext/icon"
	"ella.to/uiext/layoutx"
)

func TestIcons(t *testing.T) {
	out := os.Getenv("SHOT_DIR")
	if out == "" {
		t.Skip("set SHOT_DIR to render")
	}
	var ws []layout.Widget
	for _, ic := range icon.Builtin {
		ws = append(ws, func(gtx layout.Context) layout.Dimensions {
			return layoutx.UniformInset(6).Layout(gtx, icon.Widget(ic, 24, color.NRGBA{A: 255}))
		})
	}
	img, err := Render(480, 260, 2, func(gtx layout.Context) layout.Dimensions {
		layout.Inset{Top: 8, Left: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.X -= 16
			return layoutx.Wrap{}.Layout(gtx, ws...)
		})
		return layout.Dimensions{Size: gtx.Constraints.Max}
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(out+"/icons.png", img); err != nil {
		t.Fatal(err)
	}
}
