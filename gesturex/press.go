package gesturex

import (
	"image"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
)

// LongPress fires once when a Clickable is held for a while: a message's
// menu, a row's actions. Keep one per clickable.
//
//	if lp.Update(gtx, &row) { openMenu() }
//	row.Layout(gtx, ...)
type LongPress struct {
	// After is how long the press lasts; zero is 450 ms.
	After time.Duration

	start time.Time
	fired bool
}

// Update reports true once, the frame the press has lasted long enough.
// A click that follows a long press should be ignored: check Fired.
func (lp *LongPress) Update(gtx layout.Context, c *widget.Clickable) bool {
	after := lp.After
	if after == 0 {
		after = 450 * time.Millisecond
	}
	if !c.Pressed() {
		lp.start = time.Time{}
		return false
	}
	if lp.start.IsZero() {
		lp.start, lp.fired = gtx.Now, false
	}
	if lp.fired {
		return false
	}
	if gtx.Now.Sub(lp.start) >= after {
		lp.fired = true
		return true
	}
	gtx.Execute(op.InvalidateCmd{At: lp.start.Add(after)})
	return false
}

// Fired reports whether the current or last press became a long press
// (so its click is not a tap).
func (lp *LongPress) Fired() bool { return lp.fired }

// Hold is a press that must be held for Duration, with its progress shown
// as it goes (developer settings behind a logo, a destructive action
// confirmed by holding). Lay its area out with Layout.
type Hold struct {
	Duration time.Duration

	at    time.Time
	fired bool
}

// Layout registers w's area for the hold and lays w out; it reports true
// once, the frame the hold completes.
func (h *Hold) Layout(gtx layout.Context, w layout.Widget) (layout.Dimensions, bool) {
	done := false
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: h, Kinds: pointer.Press | pointer.Release | pointer.Cancel})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok {
			if e.Kind == pointer.Press {
				h.at, h.fired = gtx.Now, false
			} else {
				h.at = time.Time{}
			}
		}
	}
	if !h.at.IsZero() && !h.fired {
		if gtx.Now.Sub(h.at) >= h.Duration {
			h.fired, done = true, true
			h.at = time.Time{}
		} else {
			gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(50 * time.Millisecond)})
		}
	}
	d := w(gtx)
	defer clip.Rect{Max: d.Size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, h)
	return d, done
}

// Progress is how far the hold has come, 0 to 1 (0 when not held).
func (h *Hold) Progress(now time.Time) float32 {
	if h.at.IsZero() || h.Duration <= 0 {
		return 0
	}
	return min(1, float32(now.Sub(h.at))/float32(h.Duration))
}

// Held is how long the current hold has lasted.
func (h *Hold) Held(now time.Time) time.Duration {
	if h.at.IsZero() {
		return 0
	}
	return now.Sub(h.at)
}

// focusTag is the tag of a text field's box, made from its editor so no
// state is needed: tags compare equal across frames.
type focusTag struct{ ed *widget.Editor }

// FocusArea makes the whole box a text field sits in (size, at the
// origin) focus the field and bring up the soft keyboard when tapped, as
// native fields do: Gio's editor only takes taps on its line of text.
// Call it before laying out the editor, so taps on the text still reach
// the editor and place the caret.
func FocusArea(gtx layout.Context, ed *widget.Editor, size image.Point) {
	tag := focusTag{ed}
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: tag, Kinds: pointer.Press})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Press && !gtx.Focused(ed) {
			gtx.Execute(key.FocusCmd{Tag: ed})
			gtx.Execute(key.SoftKeyboardCmd{Show: true})
		}
	}
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, tag)
	pointer.CursorText.Add(gtx.Ops)
}

// EditorEvents drains ed's events, reporting whether its text changed and
// whether Enter submitted it (set ed.Submit).
func EditorEvents(gtx layout.Context, ed *widget.Editor) (changed, submitted bool) {
	for {
		ev, ok := ed.Update(gtx)
		if !ok {
			return
		}
		switch ev.(type) {
		case widget.ChangeEvent:
			changed = true
		case widget.SubmitEvent:
			submitted = true
		}
	}
}

// LineEditor sets ed up as a single-line field that submits on Enter,
// with an input hint for the soft keyboard; mask hides what is typed
// (passwords).
func LineEditor(ed *widget.Editor, hint key.InputHint, mask bool) {
	ed.SingleLine = true
	ed.Submit = true
	ed.InputHint = hint
	if mask {
		ed.Mask = '•'
	}
}

// BlockInput swallows pointer input over the constraints' maximum for
// tag: a bar over a scrolling list, a screen that is moving and must not
// take taps. Draw it over what it protects.
func BlockInput(gtx layout.Context, tag event.Tag) {
	for {
		if _, ok := gtx.Event(pointer.Filter{
			Target:  tag,
			Kinds:   pointer.Press | pointer.Release | pointer.Drag | pointer.Move | pointer.Scroll,
			ScrollX: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20},
			ScrollY: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20},
		}); !ok {
			break
		}
	}
	defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, tag)
}

// Keys drains key presses matching filters and returns them. Focus-less
// filters (no Focus set) see keys the focused widget does not take:
// shortcuts.
//
//	for _, e := range gesturex.Keys(gtx, key.Filter{Name: "F", Required: key.ModShortcut}) { ... }
func Keys(gtx layout.Context, filters ...event.Filter) []key.Event {
	var out []key.Event
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			return out
		}
		if e, ok := ev.(key.Event); ok && e.State == key.Press {
			out = append(out, e)
		}
	}
}

// Back reports whether Back was asked for: the Escape key, or Android's
// back button or gesture.
func Back(gtx layout.Context) bool {
	return len(Keys(gtx, key.Filter{Name: key.NameEscape}, key.Filter{Name: key.NameBack})) > 0
}

// KeepVisible scrolls list so its child i (the one holding the focused
// text field) is in view: once when the keyboard comes up, and when the
// focus moves to another child. last remembers the child last shown; set
// it to -1 at first. It reports whether it scrolled.
func KeepVisible(list *layout.List, i int, keyboardUp bool, last *int) bool {
	if !keyboardUp || i < 0 {
		*last = -1
		return false
	}
	if i == *last {
		return false
	}
	*last = i
	p := list.Position
	end := p.First + p.Count - 1
	if i > p.First && (i < end || (i == end && p.OffsetLast >= 0)) {
		return false // already wholly in view
	}
	if i == p.First && p.Offset <= 0 {
		return false
	}
	list.ScrollTo(i)
	return true
}

// Confirm implements "tap again to confirm" for destructive buttons: the
// first tap arms the key, a second within Window confirms.
type Confirm struct {
	// Window is how long the second tap may wait; zero is 4 seconds.
	Window time.Duration

	armed string
	until time.Time
}

// Tap reports true on the second tap of key within the window.
func (c *Confirm) Tap(key string, now time.Time) bool {
	w := c.Window
	if w == 0 {
		w = 4 * time.Second
	}
	if c.armed == key && now.Before(c.until) {
		c.armed = ""
		return true
	}
	c.armed, c.until = key, now.Add(w)
	return false
}

// Armed reports whether key waits for its second tap at now.
func (c *Confirm) Armed(key string, now time.Time) bool { return c.armed == key && now.Before(c.until) }

// Label is again while key is armed, else normal ("Delete" / "Tap again
// to delete").
func (c *Confirm) Label(key string, now time.Time, normal, again string) string {
	if c.Armed(key, now) {
		return again
	}
	return normal
}

// Wake asks for a frame when the armed key runs out of time, so its label
// goes back. Call it every frame.
func (c *Confirm) Wake(gtx layout.Context) {
	if c.armed != "" && gtx.Now.Before(c.until) {
		gtx.Execute(op.InvalidateCmd{At: c.until})
	}
}
