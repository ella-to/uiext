package kit

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"

	"ella.to/uiext/animation"
	"ella.to/uiext/draw"
	"ella.to/uiext/i18n"
	"ella.to/uiext/icon"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

// SwitchStyle is an on/off switch whose knob slides and whose track fades
// to the accent when it flips.
type SwitchStyle struct {
	Width, Height unit.Dp
	Track, On     color.NRGBA // the track off and on
	Knob          color.NRGBA
	Disabled      bool
	Description   string
	// Key keeps the knob's motion: the widget.Bool when zero. Set it when
	// the switch has none, drawn with Draw for a value kept elsewhere.
	Key any

	th *theme.Theme
	b  *widget.Bool
}

// Switch makes a switch for b.
func Switch(th *theme.Theme, b *widget.Bool) SwitchStyle {
	return SwitchStyle{
		Width: 46, Height: 28, Track: th.Palette.Field, On: th.Palette.Accent,
		Knob: color.NRGBA{255, 255, 255, 255}, th: th, b: b,
	}
}

// Layout draws the switch and handles its taps.
func (s SwitchStyle) Layout(gtx C) D {
	if s.Disabled {
		gtx = gtx.Disabled()
	}
	return s.b.Layout(gtx, func(gtx C) D { return s.Draw(gtx, s.b.Value) })
}

// Draw draws the switch showing on, without taking taps (for rows that
// take the tap themselves).
func (s SwitchStyle) Draw(gtx C, on bool) D {
	th := s.th
	w, h := gtx.Dp(s.Width), gtx.Dp(s.Height)
	r := image.Rect(0, 0, w, h)
	target := float32(0)
	if on {
		target = 1
	}
	key := s.Key
	if key == nil {
		key = s.b
	}
	p := th.Anim.Value(key).Animate(gtx, target, animation.Quick)
	track := draw.Mix(s.Track, s.On, p)
	if s.Disabled {
		track = draw.Fade(track, .4)
	}
	draw.Fill(gtx, r, h/2, track)
	if p < 1 {
		draw.Stroke(gtx, r, h/2, 1, draw.Fade(th.Palette.Border, 1-p))
	}
	k := h - 2*gtx.Dp(3)
	pad := (h - k) / 2
	x := pad + int(float32(w-2*pad-k)*p+.5)
	x = layoutx.Mirror(gtx, x, k, w) // on is to the left in right-to-left languages
	knob := image.Rect(x, pad, x+k, pad+k)
	draw.Fill(gtx, knob.Add(image.Pt(0, gtx.Dp(1))), k/2, color.NRGBA{A: 30})
	draw.Fill(gtx, knob, k/2, s.Knob)
	return D{Size: r.Max}
}

// ToggleRowStyle is a full-width row with a title, a hint and a switch,
// all of it one tap target: the rows of settings screens.
type ToggleRowStyle struct {
	Title, Hint string
	Switch      SwitchStyle
	Inset       layoutx.Inset
	Disabled    bool
	// Leading is an optional widget before the title (an icon).
	Leading layout.Widget

	th    *theme.Theme
	b     *widget.Bool
	click *widget.Clickable
	on    bool
}

// ToggleRow makes a settings row for b. title and hint are translated.
func ToggleRow(th *theme.Theme, b *widget.Bool, title, hint string) ToggleRowStyle {
	return ToggleRowStyle{
		Title: th.T(title), Hint: th.T(hint), Switch: Switch(th, b),
		Inset: layoutx.Symmetric(14, 16), th: th, b: b,
	}
}

// ToggleRowFor makes a settings row for a value kept elsewhere (a
// setting, a server's state): it shows on, and click reports taps; flip
// the value when click.Clicked. title and hint are translated.
func ToggleRowFor(th *theme.Theme, click *widget.Clickable, on bool, title, hint string) ToggleRowStyle {
	sw := Switch(th, nil)
	sw.Key = click
	return ToggleRowStyle{
		Title: th.T(title), Hint: th.T(hint), Switch: sw,
		Inset: layoutx.Symmetric(14, 16), th: th, click: click, on: on,
	}
}

// Layout draws the row and handles its taps.
func (t ToggleRowStyle) Layout(gtx C) D {
	th := t.th
	if t.Disabled {
		gtx = gtx.Disabled()
	}
	t.Switch.Disabled = t.Disabled
	on, tap := t.on, func(gtx C, w layout.Widget) D { return t.click.Layout(gtx, w) }
	if t.b != nil {
		on, tap = t.b.Value, t.b.Layout
	}
	return tap(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return t.Inset.Layout(gtx, func(gtx C) D {
			return layoutx.Row{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(layoutx.If(t.Leading != nil, func(gtx C) D {
					return layoutx.Inset{End: 14}.Layout(gtx, t.Leading)
				})),
				layout.Flexed(1, func(gtx C) D {
					return titleHint(gtx, th, t.Title, t.Hint, t.Disabled)
				}),
				layout.Rigid(layoutx.HGap(12)),
				layout.Rigid(func(gtx C) D { return t.Switch.Draw(gtx, on) }),
			)
		})
	})
}

// titleHint is a row's title with an optional hint under it.
func titleHint(gtx C, th *theme.Theme, title, hint string, disabled bool) D {
	tc, hc := th.Palette.Text, th.Palette.Muted
	if disabled {
		tc, hc = th.Palette.Faint, th.Palette.Faint
	}
	ts := th.Type.Headline
	ts.Size = th.Type.Label.Size
	return layoutx.Column(gtx,
		th.Text(ts, title).In(tc).Layout,
		layoutx.If(hint != "", func(gtx C) D {
			return layoutx.Inset{Top: 3}.Layout(gtx, th.Text(th.Type.Caption, hint).In(hc).Layout)
		}),
	)
}

// CheckStyle is a check mark in a round (or square) box, with a label.
type CheckStyle struct {
	Label  string
	Size   unit.Dp
	Square bool
	// On and Off are the box's colours when checked and not.
	On, Off, Mark color.NRGBA
	Gradient      draw.Gradient

	th *theme.Theme
	b  *widget.Bool
}

// Check makes a checkbox for b, round as in phones' pickers. label is
// translated; empty is just the box.
func Check(th *theme.Theme, b *widget.Bool, label string) CheckStyle {
	return CheckStyle{
		Label: th.T(label), Size: 24, On: th.Palette.Primary, Gradient: th.Palette.PrimaryGradient,
		Off: th.Palette.Faint, Mark: th.Palette.OnPrimary, th: th, b: b,
	}
}

// Layout draws the checkbox and handles its taps.
func (c CheckStyle) Layout(gtx C) D {
	return c.b.Layout(gtx, func(gtx C) D {
		if c.Label == "" {
			return c.Draw(gtx, c.b.Value)
		}
		return layoutx.HStack(gtx, 10, func(gtx C) D { return c.Draw(gtx, c.b.Value) },
			c.th.Text(c.th.Type.Body, c.Label).Layout)
	})
}

// Draw draws the box checked or not, without taking taps.
func (c CheckStyle) Draw(gtx C, on bool) D {
	s := gtx.Dp(c.Size)
	r := draw.Rect(image.Pt(s, s))
	rad := s / 2
	if c.Square {
		rad = s / 4
	}
	p := c.th.Anim.Value(c.b).Animate(gtx, b2f(on), animation.Quick)
	if p > 0 {
		draw.Paint(gtx, r, draw.Uniform(rad), draw.Fade(c.On, p), fadeGradient(c.Gradient, p))
		gtx.Constraints = layout.Exact(r.Max)
		animation.Scale(gtx, .6+.4*p, func(gtx C) D {
			return layout.Center.Layout(gtx, icon.Widget(icon.Check, unit.Dp(float32(c.Size)*0.66), draw.Fade(c.Mark, p)))
		})
	}
	if p < 1 {
		draw.Stroke(gtx, r, rad, float32(gtx.Dp(1.5)), draw.Fade(c.Off, 1-p))
	}
	return D{Size: r.Max}
}

func fadeGradient(g draw.Gradient, p float32) draw.Gradient {
	if g.IsZero() {
		return g
	}
	g.From, g.To = draw.Fade(g.From, p), draw.Fade(g.To, p)
	return g
}

func b2f(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// RadioStyle is one choice of a widget.Enum, drawn as a ring.
type RadioStyle struct {
	Key, Label string
	Size       unit.Dp
	On, Off    color.NRGBA

	th *theme.Theme
	e  *widget.Enum
}

// Radio makes a radio button for key of e. label is translated.
func Radio(th *theme.Theme, e *widget.Enum, key, label string) RadioStyle {
	return RadioStyle{Key: key, Label: th.T(label), Size: 22, On: th.Palette.Accent, Off: th.Palette.Faint, th: th, e: e}
}

// Layout draws the radio button and handles its taps.
func (r RadioStyle) Layout(gtx C) D {
	return r.e.Layout(gtx, r.Key, func(gtx C) D {
		box := func(gtx C) D {
			s := gtx.Dp(r.Size)
			on := r.e.Value == r.Key
			rect := draw.Rect(image.Pt(s, s))
			c := r.Off
			if on {
				c = r.On
			}
			draw.Stroke(gtx, rect, s/2, float32(gtx.Dp(2)), c)
			if on {
				in := s / 4
				draw.Fill(gtx, rect.Inset(in), s/2, c)
			}
			return D{Size: rect.Max}
		}
		if r.Label == "" {
			return box(gtx)
		}
		return layoutx.HStack(gtx, 10, box, r.th.Text(r.th.Type.Body, r.Label).Layout)
	})
}

// Segment is one choice of a segmented control.
type Segment struct {
	Key   string
	Label string
	Icon  icon.Icon
}

// SegmentedStyle is a row of choices on a track, the chosen one on a
// highlight that slides to the next choice.
type SegmentedStyle struct {
	Segments  []Segment
	Height    unit.Dp
	Track     color.NRGBA
	Highlight color.NRGBA
	Text      color.NRGBA // unselected labels
	Selected  color.NRGBA // the selected label
	Radius    unit.Dp

	th     *theme.Theme
	e      *widget.Enum
	clicks []widget.Clickable
	sel    int
}

// Segmented makes a segmented control for e. Labels are translated; e's
// value is the chosen Key (the first segment when empty).
func Segmented(th *theme.Theme, e *widget.Enum, segs ...Segment) SegmentedStyle {
	for i := range segs {
		segs[i].Label = th.T(segs[i].Label)
	}
	hl := th.Palette.Surface
	if th.Palette.Dark {
		hl = th.Palette.Hover
	}
	return SegmentedStyle{
		Segments: segs, Height: th.Feel.SmallControl, Track: th.Palette.Field, Highlight: hl,
		Text: th.Palette.Muted, Selected: th.Palette.Text, Radius: th.Shape.Medium, th: th, e: e,
	}
}

// SegmentedFor makes a segmented control for a choice kept elsewhere: it
// shows segment selected chosen, and clicks[i] reports taps on segment i
// (clicks has one per segment); change the choice when one is clicked.
// Labels are translated.
func SegmentedFor(th *theme.Theme, clicks []widget.Clickable, selected int, segs ...Segment) SegmentedStyle {
	s := Segmented(th, nil, segs...)
	s.clicks, s.sel = clicks, selected
	return s
}

// Layout draws the control and handles its taps.
func (s SegmentedStyle) Layout(gtx C) D {
	th := s.th
	n := len(s.Segments)
	if n == 0 || (s.e == nil && len(s.clicks) < n) {
		return D{}
	}
	sel := s.sel
	var key any = s.e
	if s.e != nil {
		if s.e.Value == "" {
			s.e.Value = s.Segments[0].Key
		}
		for i, sg := range s.Segments {
			if sg.Key == s.e.Value {
				sel = i
			}
		}
	} else {
		key = &s.clicks[0]
	}
	h := gtx.Dp(s.Height)
	w := gtx.Constraints.Max.X
	r := image.Rect(0, 0, w, h)
	rad := gtx.Dp(s.Radius)
	draw.Fill(gtx, r, rad, s.Track)
	pad := gtx.Dp(3)
	seg := (w - 2*pad) / n
	slot := func(i int) int { // right to left: the first choice on the right
		if i18n.IsRTL(gtx) {
			return n - 1 - i
		}
		return i
	}
	pos := th.Anim.Value(key).Animate(gtx, float32(slot(sel)), animation.Quick)
	x := pad + int(float32(seg)*pos+.5)
	hl := image.Rect(x, pad, x+seg, h-pad)
	draw.Fill(gtx, hl.Add(image.Pt(0, gtx.Dp(1))), rad-pad, color.NRGBA{A: 24})
	draw.Fill(gtx, hl, rad-pad, s.Highlight)
	for i, sg := range s.Segments {
		func() {
			defer op.Offset(image.Pt(pad+seg*slot(i), 0)).Push(gtx.Ops).Pop()
			gtx := gtx
			gtx.Constraints = layout.Exact(image.Pt(seg, h))
			tap := func(gtx C, w layout.Widget) D {
				if s.e != nil {
					return s.e.Layout(gtx, sg.Key, w)
				}
				return s.clicks[i].Layout(gtx, w)
			}
			tap(gtx, func(gtx C) D {
				c, wt := s.Text, font.Medium
				if i == sel {
					c, wt = s.Selected, font.SemiBold
				}
				ts := th.Type.Label
				ts.Size, ts.Weight = ts.Size*0.92, wt
				return layout.Center.Layout(gtx, func(gtx C) D {
					var ws []layout.Widget
					if sg.Icon != nil {
						ws = append(ws, icon.Widget(sg.Icon, unit.Dp(float32(ts.Size)*1.1), c))
					}
					if sg.Label != "" {
						ws = append(ws, th.Text(ts, sg.Label).In(c).One().Layout)
					}
					return layoutx.HStack(gtx, 6, ws...)
				})
			})
		}()
	}
	return D{Size: r.Max}
}

// ChipStyle is a selectable pill: a filter, a preset, a tag to pick.
type ChipStyle struct {
	Label    string
	Icon     icon.Icon
	Selected bool
	Height   unit.Dp

	// Colours off and on.
	Background, Foreground, BorderColor color.NRGBA
	OnBackground, OnForeground          color.NRGBA
	OnGradient                          draw.Gradient
	Press                               theme.Press

	th    *theme.Theme
	click *widget.Clickable
}

// Chip makes a chip. label is translated.
func Chip(th *theme.Theme, click *widget.Clickable, label string, selected bool) ChipStyle {
	p := &th.Palette
	return ChipStyle{
		Label: th.T(label), Selected: selected, Height: th.Feel.SmallControl,
		Background: p.Card, Foreground: p.TextSecondary, BorderColor: p.Border,
		OnBackground: p.Primary, OnForeground: p.OnPrimary, OnGradient: p.PrimaryGradient,
		Press: th.Feel.Press, th: th, click: click,
	}
}

// Layout draws the chip.
func (c ChipStyle) Layout(gtx C) D {
	th := c.th
	p := animation.Pressed(gtx, c.click)
	return squeezeIf(gtx, c.Press, p, animation.DepthButton*1.3, func(gtx C) D {
		return c.click.Layout(gtx, func(gtx C) D {
			bg, fg, grad := c.Background, c.Foreground, draw.Gradient{}
			if c.Selected {
				bg, fg, grad = c.OnBackground, c.OnForeground, c.OnGradient
			}
			gtx.Constraints.Min.Y = gtx.Dp(c.Height)
			gtx.Constraints.Min.X = max(gtx.Constraints.Min.X, gtx.Dp(c.Height))
			call, d := draw.Record(gtx, func(gtx C) D {
				return layout.Center.Layout(gtx, func(gtx C) D {
					return layoutx.Inset{Start: 14, End: 14}.Layout(gtx, func(gtx C) D {
						ts := th.Type.Label
						ts.Size *= .9
						var ws []layout.Widget
						if c.Icon != nil {
							ws = append(ws, icon.Widget(c.Icon, unit.Dp(float32(ts.Size)*1.15), fg))
						}
						ws = append(ws, th.Text(ts, c.Label).In(fg).One().Layout)
						return layoutx.HStack(gtx, 6, ws...)
					})
				})
			})
			r := d.Size.Y / 2
			rect := draw.Rect(d.Size)
			if p > 0 && c.Press != theme.PressDim {
				bg = draw.Mix(bg, fg, .12*p)
			}
			draw.Paint(gtx, rect, draw.Uniform(r), bg, grad)
			if c.Press == theme.PressDim && p > 0 {
				draw.Fill(gtx, rect, r, color.NRGBA{A: uint8(36 * p)})
			}
			if !c.Selected {
				draw.Stroke(gtx, rect, r, float32(gtx.Dp(1.2)), c.BorderColor)
			}
			call.Add(gtx.Ops)
			return d
		})
	})
}
