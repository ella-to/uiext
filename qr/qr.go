// Package qr draws QR codes: Encode turns text into modules (with
// github.com/makiuchi-d/gozxing), and Style draws them square or rounded,
// in any colours, with a quiet zone and an optional mark in the middle.
package qr

import (
	"errors"
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"

	"ella.to/uiext/draw"
)

// Level is the error correction level: how much of the code may be
// covered or damaged and still read. A mark in the middle needs Q or H.
type Level string

const (
	L Level = "L" // 7%
	M Level = "M" // 15%
	Q Level = "Q" // 25%
	H Level = "H" // 30%
)

// Matrix is a QR code's modules, row by row; true is dark.
type Matrix [][]bool

// Size is the number of modules on a side.
func (m Matrix) Size() int { return len(m) }

// Encode makes the QR code of s at level (M when empty), without a quiet
// zone: Style draws that.
func Encode(s string, level Level) (Matrix, error) {
	if level == "" {
		level = M
	}
	hints := map[gozxing.EncodeHintType]any{
		gozxing.EncodeHintType_ERROR_CORRECTION: string(level),
		gozxing.EncodeHintType_MARGIN:           0,
	}
	// Width and height 1: one pixel a module.
	bm, err := qrcode.NewQRCodeWriter().Encode(s, gozxing.BarcodeFormat_QR_CODE, 1, 1, hints)
	if err != nil {
		return nil, err
	}
	n := bm.GetWidth()
	if n == 0 || bm.GetHeight() != n {
		return nil, errors.New("qr: not a square matrix")
	}
	out := make(Matrix, n)
	for y := range n {
		out[y] = make([]bool, n)
		for x := range n {
			out[y][x] = bm.Get(x, y)
		}
	}
	return out, nil
}

// Style draws a Matrix.
type Style struct {
	Matrix Matrix
	// Size is the side of the whole code, quiet zone included; zero takes
	// the smaller of the constraints' maximum width and height.
	Size unit.Dp
	// Quiet is the quiet zone around the code, in modules (4 by the
	// standard; scanners cope with 1 or 2 on a plain background).
	Quiet        int
	Dark         color.NRGBA
	Light        color.NRGBA
	CornerRadius unit.Dp // the background's corners
	// Rounded draws modules as rounded squares, a softer look that still
	// scans: the three finder patterns stay square.
	Rounded bool
	// Mark is drawn in the middle over a clear area MarkModules wide (an
	// app's logo); encode at level Q or H to keep the code readable.
	Mark        layout.Widget
	MarkModules int
}

// New makes a style of m: black on white, a two-module quiet zone.
func New(m Matrix) Style {
	return Style{Matrix: m, Quiet: 2, Dark: color.NRGBA{11, 13, 20, 255}, Light: color.NRGBA{255, 255, 255, 255}, CornerRadius: 12}
}

// Layout draws the code.
func (s Style) Layout(gtx layout.Context) layout.Dimensions {
	side := min(gtx.Constraints.Max.X, gtx.Constraints.Max.Y)
	if s.Size > 0 {
		side = gtx.Dp(s.Size)
	}
	n := s.Matrix.Size()
	total := n + 2*s.Quiet
	if n == 0 || side <= 0 {
		return layout.Dimensions{Size: image.Pt(side, side)}
	}
	mod := side / total
	if mod < 1 {
		mod = 1
	}
	side = mod * total
	draw.Fill(gtx, image.Rect(0, 0, side, side), gtx.Dp(s.CornerRadius), s.Light)
	q := s.Quiet * mod
	// The clear area for the mark, in modules.
	mk := 0
	if s.Mark != nil {
		mk = s.MarkModules
		if mk == 0 {
			mk = n / 4
		}
		if mk%2 != n%2 {
			mk++
		}
	}
	lo, hi := (n-mk)/2, (n+mk)/2
	inMark := func(x, y int) bool { return mk > 0 && x >= lo && x < hi && y >= lo && y < hi }
	var p clip.Path
	p.Begin(gtx.Ops)
	r := float32(mod) * .22
	finder := func(x, y int) bool { return (x < 7 || x >= n-7) && y < 7 || x < 7 && y >= n-7 }
	for y, row := range s.Matrix {
		for x, on := range row {
			if !on || inMark(x, y) {
				continue
			}
			x0, y0 := float32(q+x*mod), float32(q+y*mod)
			x1, y1 := x0+float32(mod), y0+float32(mod)
			if s.Rounded && mod >= 3 && !finder(x, y) {
				roundedRect(&p, x0, y0, x1, y1, r)
			} else {
				p.MoveTo(f32.Pt(x0, y0))
				p.LineTo(f32.Pt(x1, y0))
				p.LineTo(f32.Pt(x1, y1))
				p.LineTo(f32.Pt(x0, y1))
				p.Close()
			}
		}
	}
	paint.FillShape(gtx.Ops, s.Dark, clip.Outline{Path: p.End()}.Op())
	if s.Mark != nil && mk > 0 {
		pad := mod / 2
		box := image.Rect(q+lo*mod+pad, q+lo*mod+pad, q+hi*mod-pad, q+hi*mod-pad)
		off := op.Offset(box.Min).Push(gtx.Ops)
		cg := gtx
		cg.Constraints = layout.Exact(box.Size())
		layout.Center.Layout(cg, s.Mark)
		off.Pop()
	}
	return layout.Dimensions{Size: image.Pt(side, side)}
}

func roundedRect(p *clip.Path, x0, y0, x1, y1, r float32) {
	const k = 0.5523 // a quarter circle as a cubic
	p.MoveTo(f32.Pt(x0+r, y0))
	p.LineTo(f32.Pt(x1-r, y0))
	p.CubeTo(f32.Pt(x1-r+r*k, y0), f32.Pt(x1, y0+r-r*k), f32.Pt(x1, y0+r))
	p.LineTo(f32.Pt(x1, y1-r))
	p.CubeTo(f32.Pt(x1, y1-r+r*k), f32.Pt(x1-r+r*k, y1), f32.Pt(x1-r, y1))
	p.LineTo(f32.Pt(x0+r, y1))
	p.CubeTo(f32.Pt(x0+r-r*k, y1), f32.Pt(x0, y1-r+r*k), f32.Pt(x0, y1-r))
	p.LineTo(f32.Pt(x0, y0+r))
	p.CubeTo(f32.Pt(x0, y0+r-r*k), f32.Pt(x0+r-r*k, y0), f32.Pt(x0+r, y0))
	p.Close()
}
