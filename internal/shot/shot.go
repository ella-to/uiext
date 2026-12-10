// Package shot renders widgets off screen to PNG files, for visual checks
// of uiext's components and the screenshots in its documentation.
package shot

import (
	"image"
	"image/png"
	"os"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// Render draws w into a w×h (dp) image at scale pixels per dp.
func Render(width, height int, scale float32, w layout.Widget) (*image.RGBA, error) {
	sz := image.Pt(int(float32(width)*scale), int(float32(height)*scale))
	win, err := headless.NewWindow(sz.X, sz.Y)
	if err != nil {
		return nil, err
	}
	defer win.Release()
	ops := new(op.Ops)
	gtx := layout.Context{
		Ops:         ops,
		Metric:      unit.Metric{PxPerDp: scale, PxPerSp: scale},
		Constraints: layout.Exact(sz),
		Now:         time.Unix(1_700_000_000, 0),
	}
	w(gtx)
	if err := win.Frame(ops); err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rectangle{Max: sz})
	if err := win.Screenshot(img); err != nil {
		return nil, err
	}
	return img, nil
}

// Save writes img to path as PNG.
func Save(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// renderFrames draws several frames into one window, advancing the clock
// by steps[i] before frame i, and returns the last frame: for catching an
// animation part way.
func renderFrames(width, height int, scale float32, steps []time.Duration, frame func(i int, gtx layout.Context)) (*image.RGBA, error) {
	sz := image.Pt(int(float32(width)*scale), int(float32(height)*scale))
	win, err := headless.NewWindow(sz.X, sz.Y)
	if err != nil {
		return nil, err
	}
	defer win.Release()
	now := time.Unix(1_700_000_000, 0)
	for i, d := range steps {
		now = now.Add(d)
		ops := new(op.Ops)
		gtx := layout.Context{
			Ops:         ops,
			Metric:      unit.Metric{PxPerDp: scale, PxPerSp: scale},
			Constraints: layout.Exact(sz),
			Now:         now,
		}
		frame(i, gtx)
		if err := win.Frame(ops); err != nil {
			return nil, err
		}
	}
	img := image.NewRGBA(image.Rectangle{Max: sz})
	if err := win.Screenshot(img); err != nil {
		return nil, err
	}
	return img, nil
}
