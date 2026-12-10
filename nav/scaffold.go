package nav

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"ella.to/uiext/draw"
	"ella.to/uiext/icon"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

// Scaffold is an app's frame that adapts to the window: a tab bar at the
// bottom on phones, a rail at the reading start on small tablets, a
// sidebar on big tablets and desktops. Content draws in what is left; the
// insets it is given leave room for the system bars and the chrome.
type Scaffold struct {
	Tabs        *Tabs
	Breakpoints layoutx.Breakpoints
	// Brand is shown at the top of the rail and the sidebar.
	Brand layout.Widget
	// ActionIcon draws Tabs.Action (a "+" button) in each form.
	ActionIcon icon.Icon
	// SidebarAction replaces the sidebar's action button (a full-width
	// button with a label).
	SidebarAction layout.Widget
	// SidebarExtra and SidebarFooter add to the sidebar.
	SidebarExtra  []layout.Widget
	SidebarFooter layout.Widget
	// HideTabBar hides the tab bar (a pushed screen on a phone).
	HideTabBar bool
}

// Layout draws the chrome and content. content gets the safe area it
// should keep clear: the system bars, and the tab bar on phones.
func (s *Scaffold) Layout(gtx C, th *theme.Theme, safe layoutx.SafeArea, content func(gtx C, safe layoutx.SafeArea) D) D {
	b := s.Breakpoints
	if b == (layoutx.Breakpoints{}) {
		b = layoutx.DefaultBreakpoints
	}
	size := gtx.Constraints.Max
	gtx.Constraints.Min = size
	draw.FillAll(gtx, th.Palette.Background)
	class := b.ClassOf(gtx)
	if s.Tabs == nil || len(s.Tabs.Items) == 0 {
		return content(gtx, safe)
	}
	if class == layoutx.Compact {
		inner := safe
		if !s.HideTabBar {
			inner.Bottom += 62
		}
		content(gtx, inner)
		if !s.HideTabBar {
			tb := TabBar(th, s.Tabs)
			tb.SafeBottom = safe.Bottom
			tb.ActionIcon = s.ActionIcon
			tb.Layout(gtx)
		}
		return D{Size: size}
	}
	var chrome layout.Widget
	var cw unit.Dp
	start := safe
	start.Right, start.Left = 0, 0
	if class == layoutx.Medium {
		r := Rail(th, s.Tabs)
		r.Brand, r.ActionIcon, r.Safe = s.Brand, s.ActionIcon, start
		r.Background = th.Palette.Surface
		chrome, cw = r.Layout, r.Width
	} else {
		sb := Sidebar(th, s.Tabs)
		sb.Brand, sb.Action, sb.Extra, sb.Footer, sb.Safe = s.Brand, s.SidebarAction, s.SidebarExtra, s.SidebarFooter, start
		sb.Background = th.Palette.Surface
		chrome, cw = sb.Layout, sb.Width
	}
	w := gtx.Dp(cw)
	rtl := rtlCtx(gtx)
	cx, ox := 0, w
	if rtl {
		cx, ox = size.X-w, 0
	}
	func() {
		defer op.Offset(image.Pt(cx, 0)).Push(gtx.Ops).Pop()
		cg := gtx
		cg.Constraints = layout.Exact(image.Pt(w, size.Y))
		chrome(cg)
	}()
	line := w
	if rtl {
		line = size.X - w
	}
	draw.VLine(gtx, line, .75, th.Palette.Border)
	defer op.Offset(image.Pt(ox, 0)).Push(gtx.Ops).Pop()
	cg := gtx
	cg.Constraints = layout.Exact(image.Pt(size.X-w, size.Y))
	inner := safe
	if rtl {
		inner.Right = 0
	} else {
		inner.Left = 0
	}
	content(cg, inner)
	return D{Size: size}
}
