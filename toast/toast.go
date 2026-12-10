// Package toast shows short messages that rise into view near the bottom
// of the window and fade away by themselves: "Copied", "Saved", an error
// that needs no answer. Messages queue: each shows for its duration, then
// the next.
//
//	var t toast.Toaster
//	t.Show(gtx.Now, "Copied", toast.Info)
//	...
//	t.Layout(gtx, th, bottomInset) // last, over everything
package toast

import (
	"image"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"

	"ella.to/uiext/animation"
	"ella.to/uiext/draw"
	"ella.to/uiext/icon"
	"ella.to/uiext/kit"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

// Kind is a toast's tone.
type Kind uint8

const (
	Info Kind = iota
	Success
	Warning
	Error
)

// Message is one toast.
type Message struct {
	Text string
	Kind Kind
	// Icon overrides the kind's icon; Duration the default.
	Icon     icon.Icon
	Duration time.Duration
	// Action is an optional button label ("Undo"); Toaster.Action reports
	// its taps.
	Action string
}

// Toaster queues and draws toasts.
type Toaster struct {
	// Duration is how long a toast shows; zero is 2.6 s (4 s with an
	// action).
	Duration time.Duration
	// Offset is how far above the bottom inset toasts sit; zero is 24 dp.
	Offset unit.Dp
	// MaxWidth caps a toast's width; zero is 440 dp.
	MaxWidth unit.Dp

	queue  []Message
	cur    *Message
	from   time.Time
	until  time.Time
	action widget.Clickable
	acted  bool
}

// Show queues a message of kind.
func (t *Toaster) Show(now time.Time, text string, kind Kind) {
	t.Push(now, Message{Text: text, Kind: kind})
}

// Push queues a message.
func (t *Toaster) Push(now time.Time, m Message) {
	t.queue = append(t.queue, m)
	if t.cur == nil {
		t.next(now)
	}
}

// Replace drops what is queued and shows m now.
func (t *Toaster) Replace(now time.Time, m Message) {
	t.queue = []Message{m}
	t.next(now)
}

// Dismiss hides the current toast.
func (t *Toaster) Dismiss(now time.Time) {
	if t.cur != nil && now.Before(t.until) {
		t.until = now.Add(animation.Fade)
	}
}

// Action reports, once, that the current toast's action was tapped.
func (t *Toaster) Action() bool {
	a := t.acted
	t.acted = false
	return a
}

// Showing reports whether a toast is on screen.
func (t *Toaster) Showing() bool { return t.cur != nil }

func (t *Toaster) next(now time.Time) {
	if len(t.queue) == 0 {
		t.cur = nil
		return
	}
	m := t.queue[0]
	t.queue = t.queue[1:]
	d := m.Duration
	if d == 0 {
		d = t.Duration
	}
	if d == 0 {
		d = 2600 * time.Millisecond
		if m.Action != "" {
			d = 4 * time.Second
		}
	}
	t.cur, t.from, t.until = &m, now, now.Add(d)
}

// Layout draws the current toast centred above bottom (the safe area's
// bottom, and any bar there).
func (t *Toaster) Layout(gtx layout.Context, th *theme.Theme, bottom unit.Dp) layout.Dimensions {
	if t.cur != nil && !gtx.Now.Before(t.until) {
		t.next(gtx.Now)
	}
	if t.cur == nil {
		return layout.Dimensions{}
	}
	if t.action.Clicked(gtx) {
		t.acted = true
		t.Dismiss(gtx.Now)
	}
	gtx.Execute(op.InvalidateCmd{At: t.until})
	m := t.cur
	size := gtx.Constraints.Max
	gtx.Constraints.Min = image.Point{}
	call, d := draw.Record(gtx, func(gtx layout.Context) layout.Dimensions {
		mw := t.MaxWidth
		if mw == 0 {
			mw = 440
		}
		gtx.Constraints.Max.X = max(0, min(gtx.Constraints.Max.X-gtx.Dp(32), gtx.Dp(mw)))
		return t.draw(gtx, th, m)
	})
	// It rises and fades in, and fades out at the end.
	v := float32(1)
	if !animation.Reduced() {
		in := animation.EaseOut(animation.Progress(t.from, gtx.Now, animation.Fade))
		out := float32(t.until.Sub(gtx.Now)) / float32(animation.Fade)
		v = max(0, min(in, out, 1))
		if v < 1 {
			animation.Invalidate(gtx)
		}
	}
	off := t.Offset
	if off == 0 {
		off = 24
	}
	rise := int(float32(gtx.Dp(14)) * (1 - v))
	pos := image.Pt((size.X-d.Size.X)/2, size.Y-d.Size.Y-gtx.Dp(bottom+off)+rise)
	defer op.Offset(pos).Push(gtx.Ops).Pop()
	defer paint.PushOpacity(gtx.Ops, v).Pop()
	call.Add(gtx.Ops)
	return d
}

func (t *Toaster) draw(gtx layout.Context, th *theme.Theme, m *Message) layout.Dimensions {
	p := &th.Palette
	tone := theme.Tone{Fg: p.Text, Bg: p.Card}
	ic := m.Icon
	switch m.Kind {
	case Success:
		tone.Fg = p.Success.Fg
		if ic == nil {
			ic = icon.CheckCircle
		}
	case Warning:
		tone.Fg = p.Warning.Fg
		if ic == nil {
			ic = icon.Warning
		}
	case Error:
		tone.Fg = p.Danger.Fg
		if ic == nil {
			ic = icon.Alert
		}
	}
	bg := p.Card
	if !p.Dark {
		// A dark toast on light screens, as the phones show them.
		bg = p.Text
		if m.Kind == Info {
			tone.Fg = p.Background
		}
	}
	return draw.Behind(gtx, func(gtx layout.Context) layout.Dimensions {
		return layoutx.Symmetric(12, 16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			text := p.Text
			if !p.Dark {
				text = p.Background
			}
			var ws []layout.Widget
			if ic != nil {
				ws = append(ws, icon.Widget(ic, 20, tone.Fg))
			}
			ws = append(ws, th.Text(th.Type.Caption.WithSize(th.Type.Body.Size*.92).WithWeight(500), m.Text).In(text).Layout)
			if m.Action != "" {
				ws = append(ws, func(gtx layout.Context) layout.Dimensions {
					l := kit.Link(th, &t.action, m.Action)
					if !p.Dark {
						l.Color = draw.Mix(p.Accent, p.Background, .35)
					}
					return l.Layout(gtx)
				})
			}
			return layoutx.HStack(gtx, 10, ws...)
		})
	}, func(gtx layout.Context, sz image.Point) {
		r := gtx.Dp(th.Shape.Medium)
		draw.DeepShadow(p.Shadow).Layout(gtx, sz, r)
		draw.Fill(gtx, draw.Rect(sz), r, bg)
		if p.Dark {
			draw.Stroke(gtx, draw.Rect(sz), r, 1, p.Border)
		}
	})
}
