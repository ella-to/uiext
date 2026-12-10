package nav

import (
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"

	"ella.to/uiext/draw"
	"ella.to/uiext/gesturex"
	"ella.to/uiext/icon"
	"ella.to/uiext/kit"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

// BarStyle is a screen's top bar: Back at the start, a title (and
// subtitle), and actions at the end. Centered puts the title in the middle
// as iOS does; otherwise it follows Back, as Material does.
type BarStyle struct {
	Title, Subtitle string
	// TitleWidget replaces the title text (an avatar and a name).
	TitleWidget layout.Widget
	// Back shows a back button when set.
	Back *widget.Clickable
	// BackLabel is shown beside the back chevron (iOS: the previous
	// screen's title or "Back"); empty shows the chevron alone.
	BackLabel string
	Actions   []layout.Widget
	Centered  bool
	Height    unit.Dp
	// Background fills the bar (zero: none); Divider draws a hairline
	// under it.
	Background color.NRGBA
	Divider    bool
	// SafeTop is the status bar's height above the bar.
	SafeTop unit.Dp
	// Tint colours Back and its label; zero is the palette's accent.
	Tint color.NRGBA

	th *theme.Theme
}

// Bar makes a top bar. title is translated.
func Bar(th *theme.Theme, title string) BarStyle {
	return BarStyle{Title: th.T(title), Height: 52, th: th}
}

// Layout draws the bar across the available width.
func (b BarStyle) Layout(gtx C) D {
	th := b.th
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return draw.Behind(gtx, func(gtx C) D {
		return layoutx.Inset{Top: b.SafeTop, Start: 4, End: 8}.Layout(gtx, func(gtx C) D {
			gtx.Constraints.Min.Y = gtx.Dp(b.Height)
			gtx.Constraints.Max.Y = gtx.Constraints.Min.Y
			back := layoutx.If(b.Back != nil, func(gtx C) D { return b.backButton(gtx) })
			actions := func(gtx C) D { return layoutx.HStack(gtx, 2, b.Actions...) }
			title := b.title
			if !b.Centered {
				return layoutx.Row{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(back),
					layout.Rigid(layoutx.HGap(8)),
					layout.Flexed(1, title),
					layout.Rigid(actions),
				)
			}
			return layout.Stack{Alignment: layout.Center}.Layout(gtx,
				layout.Expanded(func(gtx C) D {
					return layoutx.Row{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(back),
						layout.Flexed(1, func(gtx C) D { return D{Size: image.Pt(gtx.Constraints.Min.X, 0)} }),
						layout.Rigid(actions),
					)
				}),
				layout.Stacked(func(gtx C) D {
					gtx.Constraints.Max.X = max(0, gtx.Constraints.Max.X-gtx.Dp(2*96))
					gtx.Constraints.Min.X = 0
					return title(gtx)
				}),
			)
		})
	}, func(gtx C, sz image.Point) {
		draw.FillCorners(gtx, draw.Rect(sz), draw.Corners{}, b.Background)
		if b.Divider {
			paint.FillShape(gtx.Ops, th.Palette.Border, clip.Rect{Min: image.Pt(0, sz.Y-max(1, gtx.Dp(.75))), Max: sz}.Op())
		}
	})
}

func (b BarStyle) title(gtx C) D {
	th := b.th
	if b.TitleWidget != nil {
		return layout.W.Layout(gtx, b.TitleWidget)
	}
	align := layoutx.Start
	if b.Centered {
		align = layoutx.Center
	}
	return align.Layout(gtx, func(gtx C) D {
		t := th.Text(th.Type.Headline, b.Title).One()
		if b.Centered {
			t = t.Center()
		}
		if b.Subtitle == "" {
			return t.Layout(gtx)
		}
		s := th.Text(th.Type.Caption, b.Subtitle).In(th.Palette.Muted).One()
		if b.Centered {
			s = s.Center()
			return layoutx.Centered(gtx, t.Layout, s.Layout)
		}
		return layoutx.Column(gtx, t.Layout, s.Layout)
	})
}

func (b BarStyle) tint() color.NRGBA {
	if b.Tint != (color.NRGBA{}) {
		return b.Tint
	}
	return b.th.Palette.Accent
}

func (b BarStyle) backButton(gtx C) D {
	th := b.th
	if b.BackLabel == "" {
		ib := kit.IconButton(th, b.Back, icon.Back)
		ib.IconSize = 24
		ib.Foreground = b.tint()
		return ib.Layout(gtx)
	}
	return b.Back.Layout(gtx, func(gtx C) D {
		return layoutx.Inset{Start: 4, End: 8}.Layout(gtx, func(gtx C) D {
			return layoutx.HStack(gtx, 2, icon.Widget(icon.Back, 24, b.tint()),
				th.Text(th.Type.Headline, b.BackLabel).In(b.tint()).One().Layout)
		})
	})
}

// LargeTitle is a scrolling screen's header as iOS draws it: a large title
// at the top of the page that shrinks and fades as the page scrolls under
// a frosted bar, where the title comes back small. Gio draws no blur, so
// the frost is the background, nearly opaque, with a hairline under it.
//
// Make the screen a layout.List whose first child is LargeTitle.Title;
// draw the list, then LargeTitle.Bar over it with the list's scroll.
type LargeTitle struct {
	Title string
	// Back shows Back in the bar when set; BackLabel beside its chevron.
	Back      *widget.Clickable
	BackLabel string
	// Actions sit at the end of the bar.
	Actions []layout.Widget
	// SafeTop is the status bar's height.
	SafeTop unit.Dp
	// BarHeight is the bar's height under the status bar; zero is 46.
	BarHeight unit.Dp
	// Style is the large title's text style; zero is the theme's Display.
	Style theme.TextStyle
	// Tint colours Back in the bar; zero is the palette's accent.
	Tint color.NRGBA

	block int
}

// Scrolled is how far list has scrolled from its top in pixels, when its
// first child is first pixels tall (the large title); past it, "far".
func Scrolled(l *layout.List, first int) int {
	p := l.Position
	switch p.First {
	case 0:
		return max(0, p.Offset)
	case 1:
		return first + p.Offset
	}
	return 1 << 20
}

// state is how far the bar has come in: its frost (as soon as the page
// slides under it) and its small title (as the large one goes under).
func (lt *LargeTitle) state(gtx C, scrolled int) (frost, title float32) {
	frost = clamp01(float32(scrolled) / float32(gtx.Dp(12)))
	title = clamp01(float32(scrolled-gtx.Dp(28)) / float32(gtx.Dp(26)))
	return
}

func clamp01(v float32) float32 { return max(0, min(1, v)) }

// TitleWidget is the large title, for the list's first child: it leaves
// room for the bar and shrinks and fades as it goes under it.
func (lt *LargeTitle) TitleWidget(th *theme.Theme, scrolled int) layout.Widget {
	return func(gtx C) D {
		style := lt.Style
		if style.Size == 0 {
			style = th.Type.Display
		}
		_, t := lt.state(gtx, scrolled)
		h := lt.BarHeight
		if h == 0 {
			h = 46
		}
		return layoutx.Inset{Top: lt.SafeTop + h, Bottom: 8, Start: 20, End: 20}.Layout(gtx, func(gtx C) D {
			call, d := draw.Record(gtx, th.Text(style, lt.Title).Layout)
			scale := 1 - 0.18*t
			x := float32(0)
			if rtlCtx(gtx) {
				x = float32(d.Size.X)
			}
			tr := f32.Affine2D{}.Scale(f32.Pt(x, float32(d.Size.Y)), f32.Pt(scale, scale))
			defer op.Affine(tr).Push(gtx.Ops).Pop()
			defer paint.PushOpacity(gtx.Ops, 1-t).Pop()
			call.Add(gtx.Ops)
			return d
		})
	}
}

// Bar draws the frosted bar over the top of a screen scrolled by scrolled
// pixels, with the small title, Back and the actions. Before the page
// scrolls, only Back and the actions show. It keeps taps on it from the
// page under it.
func (lt *LargeTitle) Bar(gtx C, th *theme.Theme, scrolled int) D {
	frost, tp := lt.state(gtx, scrolled)
	w := gtx.Constraints.Max.X
	h := lt.BarHeight
	if h == 0 {
		h = 46
	}
	top := gtx.Dp(lt.SafeTop)
	full := top + gtx.Dp(h)
	if frost > 0 {
		area := clip.Rect{Max: image.Pt(w, full)}.Push(gtx.Ops)
		gesturex.BlockInput(gtx, &lt.block)
		paint.Fill(gtx.Ops, draw.Fade(draw.Alpha(th.Palette.Background, 0xF0), frost))
		area.Pop()
		line := max(1, gtx.Dp(.75))
		paint.FillShape(gtx.Ops, draw.Fade(th.Palette.Border, frost), clip.Rect{Min: image.Pt(0, full-line), Max: image.Pt(w, full)}.Op())
	}
	// The small title slides up into place as it fades in.
	if tp > 0 {
		cg := gtx
		cg.Constraints = layout.Exact(image.Pt(max(0, w-2*gtx.Dp(96)), gtx.Dp(h)))
		off := op.Offset(image.Pt(gtx.Dp(96), top+int((1-tp)*float32(gtx.Dp(10))))).Push(gtx.Ops)
		o := paint.PushOpacity(gtx.Ops, tp)
		layout.Center.Layout(cg, th.Text(th.Type.Headline, lt.Title).One().Center().Layout)
		o.Pop()
		off.Pop()
	}
	bar := BarStyle{Back: lt.Back, BackLabel: lt.BackLabel, Actions: lt.Actions, Height: h, SafeTop: lt.SafeTop, Tint: lt.Tint, th: th}
	bar.Title = ""
	return bar.Layout(gtx)
}

// blockArea keeps pointer input over r from what is under it.
func blockArea(gtx C, r image.Rectangle, tag event.Tag) {
	defer clip.Rect(r).Push(gtx.Ops).Pop()
	for {
		if _, ok := gtx.Event(pointer.Filter{Target: tag, Kinds: pointer.Press | pointer.Release | pointer.Scroll,
			ScrollY: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20}}); !ok {
			break
		}
	}
	event.Op(gtx.Ops, tag)
}
