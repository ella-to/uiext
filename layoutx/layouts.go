package layoutx

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// Gap is an empty widget v dp wide and tall: a space between rigid
// children in either axis.
func Gap(v unit.Dp) layout.Widget { return layout.Spacer{Width: v, Height: v}.Layout }

// HGap is a horizontal space.
func HGap(v unit.Dp) layout.Widget { return layout.Spacer{Width: v}.Layout }

// VGap is a vertical space.
func VGap(v unit.Dp) layout.Widget { return layout.Spacer{Height: v}.Layout }

// Nothing is an empty widget.
func Nothing(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }

// Fill takes all the space it is given: in a Flexed child, it pushes what
// follows to the end (a footer to the bottom of a column).
func Fill(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: gtx.Constraints.Min} }

// If is w when cond holds, else Nothing: for optional children.
func If(cond bool, w layout.Widget) layout.Widget {
	if cond {
		return w
	}
	return Nothing
}

// Column stacks ws top to bottom, each at its natural width from the
// reading start.
func Column(gtx layout.Context, ws ...layout.Widget) layout.Dimensions {
	return Flex{Axis: layout.Vertical}.Layout(gtx, rigid(ws)...)
}

// Stretch stacks ws top to bottom, each as wide as the column.
func Stretch(gtx layout.Context, ws ...layout.Widget) layout.Dimensions {
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rigid(ws)...)
}

// Centered stacks ws top to bottom, each centred horizontally.
func Centered(gtx layout.Context, ws ...layout.Widget) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx, rigid(ws)...)
}

// HStack lays ws out in a row from the reading start, centred vertically,
// gap apart.
func HStack(gtx layout.Context, gap unit.Dp, ws ...layout.Widget) layout.Dimensions {
	kids := make([]layout.FlexChild, 0, 2*len(ws))
	for i, w := range ws {
		if i > 0 && gap > 0 {
			kids = append(kids, layout.Rigid(HGap(gap)))
		}
		kids = append(kids, layout.Rigid(w))
	}
	return Row{Alignment: layout.Middle}.Layout(gtx, kids...)
}

// VStack lays ws out top to bottom, full width, gap apart.
func VStack(gtx layout.Context, gap unit.Dp, ws ...layout.Widget) layout.Dimensions {
	kids := make([]layout.FlexChild, 0, 2*len(ws))
	for i, w := range ws {
		if i > 0 && gap > 0 {
			kids = append(kids, layout.Rigid(VGap(gap)))
		}
		kids = append(kids, layout.Rigid(w))
	}
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
}

func rigid(ws []layout.Widget) []layout.FlexChild {
	kids := make([]layout.FlexChild, len(ws))
	for i, w := range ws {
		kids[i] = layout.Rigid(w)
	}
	return kids
}

// Natural clears the minimum width, so w keeps its natural width inside a
// stretched or centred column.
func Natural(w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = 0
		return w(gtx)
	}
}

// FullWidth makes w as wide as it may be.
func FullWidth(w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return w(gtx)
	}
}

// MaxWidth limits w to at most width dp, centred in the space when there
// is more (readable columns on wide screens).
func MaxWidth(gtx layout.Context, width unit.Dp, w layout.Widget) layout.Dimensions {
	m := gtx.Dp(width)
	if gtx.Constraints.Max.X <= m {
		return w(gtx)
	}
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return layout.N.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = m
		gtx.Constraints.Min.X = m
		return w(gtx)
	})
}

// MinHeightCenter lays w out vertically centred in a box at least minH
// high.
func MinHeightCenter(gtx layout.Context, minH unit.Dp, w layout.Widget) layout.Dimensions {
	h := gtx.Dp(minH)
	gtx.Constraints.Min.Y = 0
	m := op.Record(gtx.Ops)
	d := w(gtx)
	call := m.Stop()
	off := 0
	if d.Size.Y < h {
		off = (h - d.Size.Y) / 2
		d.Size.Y = h
	}
	defer op.Offset(image.Pt(0, off)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	return d
}

// Square lays w out in an exact size × size box.
func Square(gtx layout.Context, size unit.Dp, w layout.Widget) layout.Dimensions {
	px := gtx.Dp(size)
	gtx.Constraints = layout.Exact(image.Pt(px, px))
	return w(gtx)
}

// Wrap lays its children out in rows that wrap, like words: chips, tags,
// a keypad. Rows run from the reading start.
type Wrap struct {
	Gap     unit.Dp // between children in a row
	RowGap  unit.Dp // between rows; zero is Gap
	Align   layout.Alignment
	MaxRows int // 0: no limit; children past the last row are dropped
}

// Layout lays out ws.
func (wr Wrap) Layout(gtx layout.Context, ws ...layout.Widget) layout.Dimensions {
	g := gtx.Dp(wr.Gap)
	rg := g
	if wr.RowGap > 0 {
		rg = gtx.Dp(wr.RowGap)
	}
	maxW := gtx.Constraints.Max.X
	cgtx := gtx
	cgtx.Constraints.Min = image.Point{}
	type item struct {
		call op.CallOp
		size image.Point
	}
	type row struct {
		items []item
		w, h  int
	}
	var rows []row
	cur := row{}
	for _, w := range ws {
		m := op.Record(gtx.Ops)
		d := w(cgtx)
		call := m.Stop()
		if len(cur.items) > 0 && cur.w+g+d.Size.X > maxW {
			rows = append(rows, cur)
			cur = row{}
		}
		if len(cur.items) > 0 {
			cur.w += g
		}
		cur.items = append(cur.items, item{call, d.Size})
		cur.w += d.Size.X
		cur.h = max(cur.h, d.Size.Y)
	}
	if len(cur.items) > 0 {
		rows = append(rows, cur)
	}
	if wr.MaxRows > 0 && len(rows) > wr.MaxRows {
		rows = rows[:wr.MaxRows]
	}
	width, y := 0, 0
	for _, r := range rows {
		width = max(width, r.w)
	}
	width = max(width, gtx.Constraints.Min.X)
	for i, r := range rows {
		if i > 0 {
			y += rg
		}
		x := 0
		switch wr.Align {
		case layout.Middle:
			x = (width - r.w) / 2
		case layout.End:
			x = width - r.w
		}
		for _, it := range r.items {
			px := Mirror(gtx, x, it.size.X, width)
			t := op.Offset(image.Pt(px, y+(r.h-it.size.Y)/2)).Push(gtx.Ops)
			it.call.Add(gtx.Ops)
			t.Pop()
			x += it.size.X + g
		}
		y += r.h
	}
	return layout.Dimensions{Size: image.Pt(width, y)}
}

// Grid lays ws out in columns of equal width, gap apart, filling rows
// from the reading start.
func Grid(gtx layout.Context, columns int, gap unit.Dp, ws ...layout.Widget) layout.Dimensions {
	if columns < 1 {
		columns = 1
	}
	g := gtx.Dp(gap)
	total := gtx.Constraints.Max.X
	cw := (total - g*(columns-1)) / columns
	y := 0
	for start := 0; start < len(ws); start += columns {
		rowH := 0
		type cell struct {
			call op.CallOp
			h    int
		}
		var cells []cell
		for i := start; i < min(start+columns, len(ws)); i++ {
			cg := gtx
			cg.Constraints = layout.Constraints{Min: image.Pt(cw, 0), Max: image.Pt(cw, gtx.Constraints.Max.Y)}
			m := op.Record(gtx.Ops)
			d := ws[i](cg)
			cells = append(cells, cell{m.Stop(), d.Size.Y})
			rowH = max(rowH, d.Size.Y)
		}
		if start > 0 {
			y += g
		}
		for i, c := range cells {
			x := Mirror(gtx, i*(cw+g), cw, total)
			t := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
			c.call.Add(gtx.Ops)
			t.Pop()
		}
		y += rowH
	}
	return layout.Dimensions{Size: image.Pt(total, y)}
}
