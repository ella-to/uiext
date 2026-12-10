package nav

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"

	"ella.to/uiext/animation"
	"ella.to/uiext/draw"
	"ella.to/uiext/i18n"
	"ella.to/uiext/icon"
	"ella.to/uiext/kit"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

// Item is a destination of an app: a tab, a rail item, a sidebar entry.
type Item struct {
	Icon  icon.Icon
	Label string
	// Badge is a count shown on the item (0: none); Dot shows a plain dot.
	Badge int
	Dot   bool
}

// Tabs is the state of an app's top-level destinations, shared by the tab
// bar, the rail and the sidebar so the choice survives a resize.
type Tabs struct {
	Items      []Item
	Selected   int
	clicks     []widget.Clickable
	changed    bool
	reselected bool
	// Action is an optional primary action drawn with the destinations (a
	// tab bar's centre button, a rail's or sidebar's button).
	Action *widget.Clickable
	// ActionDisabled dims the action and keeps it from taps (adding is
	// not possible right now).
	ActionDisabled bool
}

// Update handles taps; it reports whether the selection changed.
func (t *Tabs) Update(gtx C) bool {
	t.sync()
	changed := t.changed
	t.changed = false
	for i := range t.clicks {
		if !t.clicks[i].Clicked(gtx) {
			continue
		}
		if t.Selected != i {
			t.Selected, changed = i, true
		} else {
			t.reselected = true
		}
	}
	return changed
}

// Reselected reports, once, that the selected destination was tapped
// again: phones go back to its top (and to its first screen).
func (t *Tabs) Reselected() bool {
	r := t.reselected
	t.reselected = false
	return r
}

// Select picks item i.
func (t *Tabs) Select(i int) {
	if i >= 0 && i < len(t.Items) && i != t.Selected {
		t.Selected, t.changed = i, true
	}
}

func (t *Tabs) sync() {
	if len(t.clicks) != len(t.Items) {
		t.clicks = make([]widget.Clickable, len(t.Items))
	}
}

// TabBarStyle is a phone's bottom tab bar: docked to the bottom edge and
// down into the home indicator's inset, translucent over the content,
// with an optional raised action in the middle.
type TabBarStyle struct {
	Height     unit.Dp // above the safe area; zero is 62
	SafeBottom unit.Dp
	Background color.NRGBA
	Active     color.NRGBA
	Inactive   color.NRGBA
	// ActionIcon draws Tabs.Action in the middle when set.
	ActionIcon icon.Icon
	ActionKind kit.Kind

	th   *theme.Theme
	tabs *Tabs
}

// TabBar makes a tab bar of tabs.
func TabBar(th *theme.Theme, tabs *Tabs) TabBarStyle {
	return TabBarStyle{
		Height: 62, Background: draw.Alpha(th.Palette.Surface, 0xF2),
		Active: th.Palette.Text, Inactive: th.Palette.Muted, ActionKind: kit.Accent,
		th: th, tabs: tabs,
	}
}

// Layout draws the bar at the bottom of the constraints' maximum and
// returns its size (the space content should leave at the bottom).
func (b TabBarStyle) Layout(gtx C) D {
	th, t := b.th, b.tabs
	t.sync()
	h := gtx.Dp(b.Height)
	full := h + gtx.Dp(b.SafeBottom)
	w := gtx.Constraints.Max.X
	defer op.Offset(image.Pt(0, gtx.Constraints.Max.Y-full)).Push(gtx.Ops).Pop()
	area := clip.Rect{Max: image.Pt(w, full)}.Push(gtx.Ops)
	blockArea(gtx, image.Rect(0, 0, w, full), &b.tabs.clicks) // taps and scrolls on the bar are the bar's
	paint.Fill(gtx.Ops, b.Background)
	area.Pop()
	paint.FillShape(gtx.Ops, th.Palette.Border, clip.Rect{Max: image.Pt(w, max(1, gtx.Dp(.75)))}.Op())

	n := len(t.Items)
	slots := n
	action := b.ActionIcon != nil && t.Action != nil
	if action {
		slots++
	}
	if slots == 0 {
		return D{Size: image.Pt(w, full)}
	}
	cell := w / slots
	slot := 0
	place := func(i int) int { return layoutx.Mirror(gtx, i*cell, cell, w) }
	for i := range t.Items {
		if action && slot == slots/2 {
			slot++
		}
		x := place(slot)
		slot++
		off := op.Offset(image.Pt(x, 0)).Push(gtx.Ops)
		cg := gtx
		cg.Constraints = layout.Exact(image.Pt(cell, h))
		b.item(cg, i)
		off.Pop()
	}
	if action {
		size := gtx.Dp(50)
		x := place(slots/2) + (cell-size)/2
		off := op.Offset(image.Pt(x, (h-size)/2)).Push(gtx.Ops)
		ib := kit.KindIconButton(th, t.Action, b.ActionKind, b.ActionIcon)
		ib.Size, ib.IconSize, ib.Disabled = 50, 28, t.ActionDisabled
		ib.Layout(gtx)
		off.Pop()
	}
	return D{Size: image.Pt(w, full)}
}

func (b TabBarStyle) item(gtx C, i int) {
	th, t := b.th, b.tabs
	it := t.Items[i]
	c := &t.clicks[i]
	p := animation.Pressed(gtx, c)
	c.Layout(gtx, func(gtx C) D {
		col := b.Inactive
		if t.Selected == i {
			col = b.Active
		}
		gtx.Constraints.Min = gtx.Constraints.Max
		return animation.Squeeze(gtx, p, 0.08, func(gtx C) D {
			return layout.Center.Layout(gtx, func(gtx C) D {
				ts := th.Type.Caption
				ts.Size, ts.Weight, ts.LineHeight = 11.5, 600, 0
				return layoutx.Centered(gtx,
					func(gtx C) D { return withBadge(gtx, th, it, icon.Widget(it.Icon, 25, col)) },
					layoutx.VGap(3),
					th.Text(ts, th.T(it.Label)).In(col).One().Layout,
				)
			})
		})
	})
}

// withBadge draws an item's icon with its count or dot at the top end.
func withBadge(gtx C, th *theme.Theme, it Item, ic layout.Widget) D {
	call, d := draw.Record(gtx, ic)
	call.Add(gtx.Ops)
	switch {
	case it.Badge > 0:
		cg := gtx
		cg.Constraints.Min = image.Point{}
		bc, bd := draw.Record(cg, kit.Count(th, it.Badge).Layout)
		x := d.Size.X - bd.Size.X/2
		if i18n.IsRTL(gtx) {
			x = -bd.Size.X / 2
		}
		st := op.Offset(image.Pt(x, -bd.Size.Y/3)).Push(gtx.Ops)
		bc.Add(gtx.Ops)
		st.Pop()
	case it.Dot:
		s := gtx.Dp(8)
		x := layoutx.Mirror(gtx, d.Size.X-s/2, s, d.Size.X)
		draw.Fill(gtx, image.Rect(x, -s/4, x+s, -s/4+s), s/2, th.Palette.Danger.Fg)
	}
	return d
}

// RailStyle is a small tablet's navigation: a column of icons with labels
// at the reading start, an optional brand at the top and action at the
// bottom.
type RailStyle struct {
	Width      unit.Dp // zero is 92
	Brand      layout.Widget
	ActionIcon icon.Icon
	ActionKind kit.Kind
	Selected   color.NRGBA // the pill behind the selected item
	Active     color.NRGBA
	Inactive   color.NRGBA
	Background color.NRGBA
	Safe       layoutx.SafeArea

	th   *theme.Theme
	tabs *Tabs
}

// Rail makes a rail of tabs.
func Rail(th *theme.Theme, tabs *Tabs) RailStyle {
	return RailStyle{
		Width: 92, ActionKind: kit.Accent, Selected: th.Palette.Field,
		Active: th.Palette.Text, Inactive: th.Palette.Muted, th: th, tabs: tabs,
	}
}

// Layout draws the rail down the constraints' height.
func (r RailStyle) Layout(gtx C) D {
	th, t := r.th, r.tabs
	t.sync()
	w := gtx.Dp(r.Width)
	size := image.Pt(w, gtx.Constraints.Max.Y)
	gtx.Constraints = layout.Exact(size)
	draw.FillAll(gtx, r.Background)
	layoutx.Inset{Top: r.Safe.Top + 18, Bottom: r.Safe.Bottom + 18}.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min = gtx.Constraints.Max
		kids := []layout.FlexChild{
			layout.Rigid(layoutx.If(r.Brand != nil, func(gtx C) D {
				return layoutx.Inset{Bottom: 20}.Layout(gtx, r.Brand)
			})),
		}
		for i := range t.Items {
			kids = append(kids, layout.Rigid(func(gtx C) D { return r.item(gtx, i) }))
		}
		kids = append(kids, layout.Flexed(1, layoutx.Fill))
		if r.ActionIcon != nil && t.Action != nil {
			kids = append(kids, layout.Rigid(func(gtx C) D {
				ib := kit.KindIconButton(th, t.Action, r.ActionKind, r.ActionIcon)
				ib.Size, ib.IconSize, ib.Disabled = 56, 28, t.ActionDisabled
				return ib.Layout(gtx)
			}))
		}
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx, kids...)
	})
	return D{Size: size}
}

func (r RailStyle) item(gtx C, i int) D {
	th, t := r.th, r.tabs
	it := t.Items[i]
	return layoutx.Inset{Bottom: 8}.Layout(gtx, func(gtx C) D {
		return t.clicks[i].Layout(gtx, func(gtx C) D {
			col := r.Inactive
			if t.Selected == i {
				col = r.Active
			}
			gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(76), gtx.Dp(66)))
			if t.Selected == i {
				draw.Fill(gtx, draw.Rect(gtx.Constraints.Max), gtx.Dp(18), r.Selected)
			}
			return layout.Center.Layout(gtx, func(gtx C) D {
				ts := th.Type.Caption
				ts.Size, ts.Weight, ts.LineHeight = 12.5, 600, 0
				return layoutx.Centered(gtx,
					func(gtx C) D { return withBadge(gtx, th, it, icon.Widget(it.Icon, 24, col)) },
					layoutx.VGap(4),
					th.Text(ts, th.T(it.Label)).In(col).One().Layout,
				)
			})
		})
	})
}

// SidebarStyle is a big tablet's or a desktop's navigation: a brand, an
// optional action, the destinations with their counts, and any extra
// sections and a footer (a plan meter, the account).
type SidebarStyle struct {
	Width  unit.Dp // zero is 280
	Brand  layout.Widget
	Action layout.Widget
	// Extra is laid out after the destinations (folders, spaces).
	Extra  []layout.Widget
	Footer layout.Widget
	// Selected and OnSelected colour the selected item's pill and content.
	Selected, OnSelected, Item color.NRGBA
	Background                 color.NRGBA
	Safe                       layoutx.SafeArea
	// Counts shows Badge as a count at the end of each item rather than on
	// its icon.
	Counts bool

	th   *theme.Theme
	tabs *Tabs
}

// Sidebar makes a sidebar of tabs.
func Sidebar(th *theme.Theme, tabs *Tabs) SidebarStyle {
	return SidebarStyle{
		Width: 280, Selected: th.Palette.Primary, OnSelected: th.Palette.OnPrimary, Item: th.Palette.TextSecondary,
		Counts: true, th: th, tabs: tabs,
	}
}

// Layout draws the sidebar down the constraints' height.
func (s SidebarStyle) Layout(gtx C) D {
	t := s.tabs
	t.sync()
	w := gtx.Dp(s.Width)
	size := image.Pt(w, gtx.Constraints.Max.Y)
	gtx.Constraints = layout.Exact(size)
	draw.FillAll(gtx, s.Background)
	layoutx.Inset{Top: s.Safe.Top + 22, Bottom: s.Safe.Bottom + 18, Start: 16, End: 16}.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min = gtx.Constraints.Max
		var kids []layout.FlexChild
		if s.Brand != nil {
			kids = append(kids, layout.Rigid(func(gtx C) D { return layoutx.Inset{Start: 6, Bottom: 18}.Layout(gtx, s.Brand) }))
		}
		if s.Action != nil {
			kids = append(kids, layout.Rigid(func(gtx C) D { return layoutx.Inset{Bottom: 14}.Layout(gtx, s.Action) }))
		}
		for i := range t.Items {
			kids = append(kids, layout.Rigid(func(gtx C) D {
				return s.NavItem(gtx, &t.clicks[i], t.Items[i], t.Selected == i)
			}))
		}
		for _, e := range s.Extra {
			kids = append(kids, layout.Rigid(e))
		}
		kids = append(kids, layout.Flexed(1, layoutx.Fill))
		if s.Footer != nil {
			kids = append(kids, layout.Rigid(s.Footer))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
	})
	return D{Size: size}
}

// NavItem draws one sidebar entry; use it for extra entries (folders)
// with clickables of your own.
func (s SidebarStyle) NavItem(gtx C, c *widget.Clickable, it Item, on bool) D {
	th := s.th
	return layoutx.Inset{Bottom: 4}.Layout(gtx, func(gtx C) D {
		return c.Layout(gtx, func(gtx C) D {
			bg, fg := color.NRGBA{}, s.Item
			if on {
				bg, fg = s.Selected, s.OnSelected
			} else if c.Hovered() {
				bg = th.Palette.Hover
			}
			h := gtx.Dp(48)
			size := image.Pt(gtx.Constraints.Max.X, h)
			draw.Fill(gtx, draw.Rect(size), gtx.Dp(th.Shape.Medium), bg)
			gtx.Constraints = layout.Exact(size)
			layoutx.Inset{Start: 12, End: 12}.Layout(gtx, func(gtx C) D {
				return layoutx.Row{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						if s.Counts {
							return icon.Widget(it.Icon, 22, fg)(gtx)
						}
						return withBadge(gtx, th, it, icon.Widget(it.Icon, 22, fg))
					}),
					layout.Rigid(layoutx.HGap(12)),
					layout.Flexed(1, th.Text(th.Type.Label, th.T(it.Label)).In(fg).One().Layout),
					layout.Rigid(layoutx.If(s.Counts && it.Badge > 0, func(gtx C) D {
						tone := theme.Tone{Fg: th.Palette.Muted, Bg: th.Palette.Field}
						if on {
							tone = theme.Tone{Fg: fg, Bg: draw.Fade(fg, .18)}
						}
						tag := kit.Tag(th, "", tone)
						tag.Label = th.Language.Digits(itoa(it.Badge))
						return tag.Layout(gtx)
					})),
				)
			})
			return D{Size: size}
		})
	})
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func rtlCtx(gtx C) bool { return i18n.IsRTL(gtx) }
