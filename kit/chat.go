package kit

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"

	"ella.to/uiext/draw"
	"ella.to/uiext/i18n"
	"ella.to/uiext/icon"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

// BubbleStyle is a chat message's bubble: rounded, with a smaller corner
// on the sender's side for the last message of a run (its "tail").
// Outgoing bubbles sit at the reading end in the primary fill; incoming
// at the start in the card colour.
type BubbleStyle struct {
	Outgoing bool
	// Tail sharpens the corner toward the sender (the last bubble of a
	// run of messages).
	Tail bool
	// MaxWidth is the widest a bubble grows, as a share of the space
	// (0.78) and in dp (520), whichever is smaller.
	MaxShare float32
	MaxWidth unit.Dp

	Background color.NRGBA
	Gradient   draw.Gradient
	Foreground color.NRGBA
	Radius     unit.Dp
	TailRadius unit.Dp
	Inset      layoutx.Inset

	th *theme.Theme
}

// Bubble makes a bubble; its content's text should use Foreground.
func Bubble(th *theme.Theme, outgoing bool) BubbleStyle {
	p := &th.Palette
	b := BubbleStyle{
		Outgoing: outgoing, MaxShare: .78, MaxWidth: 520,
		Background: p.Card, Foreground: p.Text, Radius: 18, TailRadius: 6,
		Inset: layoutx.Inset{Top: 8, Bottom: 7, Start: 12, End: 12}, th: th,
	}
	if outgoing {
		b.Background, b.Gradient, b.Foreground = p.Primary, p.PrimaryGradient, p.OnPrimary
	}
	return b
}

// Text is a bubble's text line in its foreground colour, laid out in the
// text's own direction.
func (b BubbleStyle) Text(s string) layout.Widget {
	return b.th.Text(b.th.Type.Body, EmojiSpaces(s)).In(b.Foreground).Own().Layout
}

// Layout draws content in the bubble, aligned to its side of a full-width
// row.
func (b BubbleStyle) Layout(gtx C, content layout.Widget) D {
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	maxW := min(int(float32(gtx.Constraints.Max.X)*b.MaxShare), gtx.Dp(b.MaxWidth))
	dir := layoutx.Start
	if b.Outgoing {
		dir = layoutx.End
	}
	return dir.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = 0
		gtx.Constraints.Max.X = maxW
		return b.Draw(gtx, content)
	})
}

// Draw draws the bubble around content at its natural size, without
// aligning it.
func (b BubbleStyle) Draw(gtx C, content layout.Widget) D {
	call, d := draw.Record(gtx, func(gtx C) D { return b.Inset.Layout(gtx, content) })
	draw.Paint(gtx, draw.Rect(d.Size), b.corners(gtx), b.Background, b.Gradient)
	call.Add(gtx.Ops)
	return d
}

// Shape is the bubble's outline at size: to clip what is drawn over it
// (an effect, a picture).
func (b BubbleStyle) Shape(gtx C, size image.Point) clip.RRect {
	return draw.RRect(draw.Rect(size), b.corners(gtx))
}

func (b BubbleStyle) corners(gtx C) draw.Corners {
	big, small := gtx.Dp(b.Radius), gtx.Dp(b.TailRadius)
	cs := draw.Uniform(big)
	if b.Tail {
		// The tail points at the bubble's side: the end for outgoing.
		if b.Outgoing != i18n.IsRTL(gtx) {
			cs.SE = small
		} else {
			cs.SW = small
		}
	}
	return cs
}

// DaySeparator is a centred pill naming a day between messages ("Today").
func DaySeparator(th *theme.Theme, label string) layout.Widget {
	return func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layoutx.Symmetric(10, 0).Layout(gtx, func(gtx C) D {
			return layout.Center.Layout(gtx, func(gtx C) D {
				t := Tag(th, "", theme.Tone{Fg: th.Palette.Muted, Bg: th.Palette.Field})
				t.Label = label
				t.Inset = layoutx.Symmetric(4, 12)
				return t.Layout(gtx)
			})
		})
	}
}

// ComposerStyle is a message composer: an optional button at the start
// (attach), a pill text field, and a round send button that lights up
// when there is something to send (or another action when there is not,
// such as recording).
type ComposerStyle struct {
	Input InputStyle
	// Start is an optional button before the field.
	Start layout.Widget
	// Idle replaces the send button while the field is empty (a
	// microphone).
	Idle      layout.Widget
	SendIcon  icon.Icon
	CanSend   bool
	Inset     layoutx.Inset
	ButtonDim unit.Dp

	th   *theme.Theme
	send *widget.Clickable
	ed   *widget.Editor
}

// Composer makes a composer for ed; send is the send button. hint is
// translated.
func Composer(th *theme.Theme, ed *widget.Editor, send *widget.Clickable, hint string) ComposerStyle {
	in := Input(th, ed, hint)
	in.Pill = true
	in.MinHeight = 42
	in.Inset = layoutx.Symmetric(10, 16)
	return ComposerStyle{
		Input: in, SendIcon: icon.ArrowUp, Inset: layoutx.Symmetric(8, 10), ButtonDim: 42,
		th: th, send: send, ed: ed, CanSend: true,
	}
}

// Layout draws the composer across the available width.
func (c ComposerStyle) Layout(gtx C) D {
	th := c.th
	has := c.ed.Len() > 0
	return c.Inset.Layout(gtx, func(gtx C) D {
		return layoutx.Row{Alignment: layout.End}.Layout(gtx,
			layout.Rigid(layoutx.If(c.Start != nil, func(gtx C) D {
				return layoutx.Inset{End: 6}.Layout(gtx, c.Start)
			})),
			layout.Flexed(1, c.Input.Layout),
			layout.Rigid(layoutx.HGap(8)),
			layout.Rigid(func(gtx C) D {
				if !has && c.Idle != nil {
					return c.Idle(gtx)
				}
				b := KindIconButton(th, c.send, Primary, c.SendIcon)
				b.Size, b.Round, b.IconSize = c.ButtonDim, true, c.ButtonDim*.48
				b.Shadow = theme.ShadowNone
				b.Disabled = !has || !c.CanSend
				return b.Layout(gtx)
			}),
		)
	})
}
