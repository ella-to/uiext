package shot

import (
	"os"
	"testing"

	"gioui.org/font"
	"gioui.org/layout"

	"ella.to/uiext/draw"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

// TestPersianWeights renders Persian at each weight: they must differ.
func TestPersianWeights(t *testing.T) {
	dir := os.Getenv("SHOT_DIR")
	if dir == "" {
		t.Skip("set SHOT_DIR to render")
	}
	th := themes()["paper-light"]
	img, err := Render(360, 300, 2, func(gtx layout.Context) layout.Dimensions {
		draw.FillAll(gtx, th.Palette.Background)
		var ws []layout.Widget
		for _, w := range []font.Weight{font.Normal, font.Medium, font.SemiBold, font.Bold, font.Black} {
			ws = append(ws, th.Text(theme.TextStyle{Size: 26, Weight: w}, "سلام، موتور کار کرد؟ 🎉").Layout)
		}
		return layoutx.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layoutx.VStack(gtx, 6, ws...) })
	})
	if err != nil {
		t.Fatal(err)
	}
	Save(dir+"/fa-weights.png", img)
}
