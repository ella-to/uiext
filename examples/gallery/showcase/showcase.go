// Package showcase lays out every uiext component on pages, for the
// gallery app and for screenshots of the documentation.
package showcase

import (
	"time"

	"gioui.org/layout"
	"gioui.org/widget"

	"ella.to/uiext/icon"
	"ella.to/uiext/kit"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

type (
	C = layout.Context
	D = layout.Dimensions
)

// State is the widget state of the showcase pages.
type State struct {
	Primary, Secondary, Outline, Danger, Accent, Elevated, Disabled, Loading widget.Clickable
	Link, Plain, Filled, Fab                                                 widget.Clickable
	Name, Email, Search, Notes, Message                                      widget.Editor
	Send, Attach                                                             widget.Clickable
	Notify, Sync, Check1, Check2                                             widget.Bool
	Size, Mode                                                               widget.Enum
	Chips                                                                    [5]widget.Clickable
	ChipOn                                                                   [5]bool
	Rows                                                                     [4]widget.Clickable
	Actions                                                                  [4]widget.Clickable
	Volume                                                                   widget.Float
	List                                                                     layout.List

	inited bool
}

// Init sets the state up with sample values; it is safe to call every
// frame.
func (s *State) Init() {
	if s.inited {
		return
	}
	s.inited = true
	s.List.Axis = layout.Vertical
	s.Name.SingleLine, s.Email.SingleLine, s.Search.SingleLine = true, true, true
	s.Email.SetText("ada@example.com")
	s.Notify.Value = true
	s.Check1.Value = true
	s.ChipOn[1] = true
	s.Volume.Value = .62
}

// Update handles the state's events (chips toggle).
func (s *State) Update(gtx C) {
	for i := range s.Chips {
		if s.Chips[i].Clicked(gtx) {
			s.ChipOn[i] = !s.ChipOn[i]
		}
	}
	for s.Send.Clicked(gtx) {
		s.Message.SetText("")
	}
}

// Section is a titled group of the showcase.
type Section struct {
	Title string
	Body  func(gtx C, th *theme.Theme, s *State) D
}

// Sections are the showcase's groups, in order.
var Sections = []Section{
	{"Buttons", buttons},
	{"Fields", fields},
	{"Toggles", toggles},
	{"Identity", identity},
	{"Progress", progress},
	{"Lists", lists},
	{"Feedback", feedback},
	{"Chat", chat},
}

// Layout draws every section in a scrolling column.
func Layout(gtx C, th *theme.Theme, s *State) D {
	s.Init()
	s.Update(gtx)
	return s.List.Layout(gtx, len(Sections), func(gtx C, i int) D {
		return layoutx.Inset{Start: 20, End: 20, Bottom: 8}.Layout(gtx, func(gtx C) D {
			return SectionLayout(gtx, th, s, Sections[i])
		})
	})
}

// SectionLayout draws one section with its heading.
func SectionLayout(gtx C, th *theme.Theme, s *State, sec Section) D {
	s.Init()
	return layoutx.Stretch(gtx,
		kit.Section(th, sec.Title).Layout,
		func(gtx C) D { return sec.Body(gtx, th, s) },
	)
}

func buttons(gtx C, th *theme.Theme, s *State) D {
	primary := kit.Button(th, &s.Primary, "Save changes")
	primary.Icon = icon.Check
	primary.FullWidth = true
	loading := kit.KindButton(th, &s.Loading, kit.Secondary, "Syncing")
	loading.Loading = true
	disabled := kit.Button(th, &s.Disabled, "Disabled")
	disabled.Disabled = true
	next := kit.KindButton(th, &s.Outline, kit.Outline, "Next")
	next.Icon, next.IconAfter = icon.ArrowNext, true
	return layoutx.VStack(gtx, 12,
		primary.Layout,
		func(gtx C) D {
			return layoutx.Wrap{Gap: 10}.Layout(gtx,
				kit.KindButton(th, &s.Secondary, kit.Secondary, "Secondary").Layout,
				next.Layout,
				kit.KindButton(th, &s.Danger, kit.Danger, "Delete").Layout,
				kit.KindButton(th, &s.Accent, kit.Accent, "Accent").Layout,
				kit.KindButton(th, &s.Elevated, kit.Elevated, "Elevated").Layout,
				loading.Layout,
				disabled.Layout,
			)
		},
		func(gtx C) D {
			fab := kit.KindIconButton(th, &s.Fab, kit.Accent, icon.Plus)
			filled := kit.KindIconButton(th, &s.Filled, kit.Primary, icon.QR)
			soft := kit.KindIconButton(th, &s.Plain, kit.Secondary, icon.Search)
			return layoutx.Wrap{Gap: 14}.Layout(gtx,
				kit.IconButton(th, &s.Plain, icon.Settings).Layout,
				soft.Layout, filled.Layout, fab.Layout,
				kit.Link(th, &s.Link, "Forgot password?").Layout,
			)
		},
	)
}

func fields(gtx C, th *theme.Theme, s *State) D {
	name := kit.Field(th, &s.Name, "Name", "Ada Lovelace")
	name.Help = "Shown to the people you write to."
	email := kit.Field(th, &s.Email, "Email", "you@example.com")
	email.Error = "That address is already taken."
	search := kit.Input(th, &s.Search, "Search")
	search.Pill = true
	search.Leading = icon.Widget(icon.Search, 20, th.Palette.Muted)
	return layoutx.VStack(gtx, 14,
		name.Layout, email.Layout, search.Layout,
		kit.TextArea(th, &s.Notes, "Notes", 3).Layout,
	)
}

func toggles(gtx C, th *theme.Theme, s *State) D {
	return layoutx.VStack(gtx, 14,
		func(gtx C) D {
			return kit.Group(th).Layout(gtx,
				kit.ToggleRow(th, &s.Notify, "Notifications", "A banner for each new message").Layout,
				kit.ToggleRow(th, &s.Sync, "Sync over cellular", "").Layout,
			)
		},
		kit.Segmented(th, &s.Mode,
			kit.Segment{Key: "system", Label: "System"},
			kit.Segment{Key: "light", Label: "Light", Icon: icon.Sun},
			kit.Segment{Key: "dark", Label: "Dark", Icon: icon.Moon},
		).Layout,
		func(gtx C) D {
			labels := []string{"All", "Codes", "Keys", "Notes", "Shared"}
			ws := make([]layout.Widget, len(labels))
			for i, l := range labels {
				ws[i] = kit.Chip(th, &s.Chips[i], l, s.ChipOn[i]).Layout
			}
			return layoutx.Wrap{Gap: 8}.Layout(gtx, ws...)
		},
		func(gtx C) D {
			return layoutx.Wrap{Gap: 18, RowGap: 12}.Layout(gtx,
				kit.Check(th, &s.Check1, "Remember me").Layout,
				kit.Check(th, &s.Check2, "").Layout,
				kit.Radio(th, &s.Size, "s", "Small").Layout,
				kit.Radio(th, &s.Size, "m", "Medium").Layout,
			)
		},
		kit.Slider(th, &s.Volume).Layout,
	)
}

func identity(gtx C, th *theme.Theme, s *State) D {
	av := func(name string, f func(*kit.AvatarStyle)) layout.Widget {
		a := kit.Avatar(th, name, "")
		if f != nil {
			f(&a)
		}
		return a.Layout
	}
	return layoutx.VStack(gtx, 14,
		func(gtx C) D {
			return layoutx.HStack(gtx, 12,
				av("Ada Lovelace", func(a *kit.AvatarStyle) { a.Online = true }),
				av("Grace Hopper", nil),
				av("Design Team", func(a *kit.AvatarStyle) { a.Square = true }),
				av("News", func(a *kit.AvatarStyle) { a.Square, a.Icon = true, icon.Megaphone }),
				kit.Count(th, 3).Layout,
				kit.Count(th, 120).Layout,
			)
		},
		func(gtx C) D {
			return layoutx.Wrap{Gap: 8}.Layout(gtx,
				kit.Tag(th, "admin", th.Palette.Info).Layout,
				kit.Tag(th, "verified", th.Palette.Success).Layout,
				kit.Tag(th, "expires soon", th.Palette.Warning).Layout,
				kit.Tag(th, "blocked", th.Palette.Danger).Layout,
				kit.Tag(th, "Pro", th.Palette.Tone("accent")).Layout,
			)
		},
		func(gtx C) D {
			return layoutx.HStack(gtx, 12,
				kit.Logo(th, icon.Shield).Layout,
				kit.Tile(th, icon.Key, th.Palette.ToneFor("keys")).Layout,
				kit.Tile(th, icon.WiFi, th.Palette.ToneFor("home")).Layout,
				kit.Tile(th, icon.Card, th.Palette.ToneFor("bank")).Layout,
				kit.Tile(th, icon.Mail, th.Palette.ToneFor("mail")).Layout,
			)
		},
	)
}

func progress(gtx C, th *theme.Theme, s *State) D {
	levels := []float32{.2, .5, .8, .4, .9, .3, .6, .7, .2, .5, .95, .4, .3, .6, .8, .5, .2, .7, .4, .6}
	usage := kit.Meter(th, .64)
	usage.Color = th.Palette.Success.Fg
	return layoutx.VStack(gtx, 16,
		func(gtx C) D {
			return layoutx.HStack(gtx, 18,
				kit.Spinner(th).Layout,
				kit.Countdown(th, 22, 30).Layout,
				kit.Countdown(th, 8, 30).Layout,
				kit.Countdown(th, 3, 30).Layout,
				kit.Ring(th, .4).Layout,
			)
		},
		usage.Layout,
		kit.LevelBars(th, levels).Layout,
	)
}

func lists(gtx C, th *theme.Theme, s *State) D {
	now := time.Date(2026, 12, 10, 14, 30, 0, 0, time.Local)
	ada := kit.ListRow(th, &s.Rows[0], "Ada Lovelace", "The engine runs! Come and see it 🎉")
	ada.Leading = kit.Avatar(th, "Ada Lovelace", "").Layout
	ada.Meta = th.Language.Stamp(now.Add(-2*time.Hour), now)
	ada.Trailing = kit.Count(th, 2).Layout
	team := kit.ListRow(th, &s.Rows[1], "Design Team", "Grace: shipped the new icons")
	a := kit.Avatar(th, "Design Team", "")
	a.Square = true
	team.Leading = a.Layout
	team.Meta = th.Language.Stamp(now.Add(-26*time.Hour), now)
	del := kit.ActionTile(th, &s.Actions[3], icon.Trash, "Delete")
	del.Danger = true
	return layoutx.VStack(gtx, 14,
		func(gtx C) D {
			return kit.Group(th).Layout(gtx,
				ada.Layout, team.Layout,
				kit.NavRow(th, &s.Rows[2], icon.Palette, th.Palette.Accent, "Appearance", "Dark, light or as the system").Layout,
				kit.NavRow(th, &s.Rows[3], icon.Shield, th.Palette.Success.Fg, "Privacy", "").Layout,
			)
		},
		func(gtx C) D {
			return layoutx.Grid(gtx, 4, 10,
				kit.ActionTile(th, &s.Actions[0], icon.Copy, "Copy").Layout,
				kit.ActionTile(th, &s.Actions[1], icon.Move, "Move").Layout,
				kit.ActionTile(th, &s.Actions[2], icon.Share, "Share").Layout,
				del.Layout,
			)
		},
	)
}

func feedback(gtx C, th *theme.Theme, s *State) D {
	info := kit.Banner(th, th.Palette.Info, "You are offline. Messages will be sent when you reconnect.")
	info.Icon = icon.WiFiOff
	warn := kit.Banner(th, th.Palette.Warning, "Your plan is almost full.")
	warn.Title = th.T("Storage")
	warn.Icon = icon.Storage
	return layoutx.VStack(gtx, 10,
		kit.ErrorBanner(th, "Wrong password. Try again.").Layout,
		info.Layout, warn.Layout,
		func(gtx C) D {
			gtx.Constraints.Max.Y = gtx.Dp(300)
			e := kit.Empty(th, icon.Vault, "No secrets yet", "Add a password, a key or a 2FA code: it is encrypted on this device before it leaves.")
			b := kit.Button(th, &s.Primary, "Add a secret")
			b.Icon = icon.Plus
			e.Action = b.Layout
			return kit.Card(th).Padded(20).Layout(gtx, e.Layout)
		},
	)
}

func chat(gtx C, th *theme.Theme, s *State) D {
	in := kit.Bubble(th, false)
	out := kit.Bubble(th, true)
	outTail := out
	outTail.Tail = true
	inTail := in
	inTail.Tail = true
	attach := kit.IconButton(th, &s.Attach, icon.Attach)
	attach.Foreground = th.Palette.Muted
	comp := kit.Composer(th, &s.Message, &s.Send, "Message")
	comp.Start = attach.Layout
	return layoutx.VStack(gtx, 4,
		kit.DaySeparator(th, th.Language.T("Today")),
		func(gtx C) D { return in.Layout(gtx, in.Text("Did the engine run?")) },
		func(gtx C) D { return inTail.Layout(gtx, inTail.Text("سلام! موتور کار کرد؟")) },
		func(gtx C) D {
			return out.Layout(gtx, func(gtx C) D {
				return layoutx.Column(gtx,
					func(gtx C) D {
						return layoutx.Inset{Bottom: 6}.Layout(gtx, kit.Quote(th, "Ada", "Did the engine run?").OnFill(out.Foreground).Layout)
					},
					out.Text("It did — first try."),
				)
			})
		},
		func(gtx C) D { return outTail.Layout(gtx, outTail.Text("Come and see it 🎉")) },
		func(gtx C) D { return kit.Card(th).Layout(gtx, comp.Layout) },
	)
}
