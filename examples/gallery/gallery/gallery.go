// Package gallery is the uiext gallery app's interface, separate from its
// window so that it can be laid out in tests and screenshots.
package gallery

import (
	"embed"
	"strings"
	"time"

	"gioui.org/layout"
	"gioui.org/widget"

	"ella.to/uiext/animation"
	"ella.to/uiext/draw"
	"ella.to/uiext/examples/gallery/showcase"
	"ella.to/uiext/fonts"
	"ella.to/uiext/fonts/instrumentserif"
	"ella.to/uiext/fonts/inter"
	"ella.to/uiext/fonts/jetbrainsmono"
	"ella.to/uiext/fonts/notoemoji"
	"ella.to/uiext/fonts/vazirmatn"
	"ella.to/uiext/gesturex"
	"ella.to/uiext/i18n"
	"ella.to/uiext/icon"
	"ella.to/uiext/kit"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/nav"
	"ella.to/uiext/sheet"
	"ella.to/uiext/theme"
	"ella.to/uiext/toast"
)

type (
	C = layout.Context
	D = layout.Dimensions
)

//go:embed locales/*.json
var localeFS embed.FS

// App is the gallery.
type App struct {
	th      *theme.Theme
	catalog *i18n.Catalog

	// Settings.
	style, appearance, lang widget.Enum
	reduce                  widget.Bool
	systemDark              bool

	tabs     nav.Tabs
	scaffold nav.Scaffold
	add      widget.Clickable

	// Components: an index of sections, each pushed as a page.
	stack     nav.Stack
	index     layout.List
	rows      []widget.Clickable
	back      widget.Clickable
	pageList  layout.List
	showcase  showcase.State
	section   int
	indexPage nav.Page

	// Sheets and toasts.
	sheet sheet.Sheet
	open  [5]widget.Clickable
	// A sheet with detents over the playground, and its freeze switch.
	places     sheet.Sheet
	freeze     widget.Bool
	placeRows  [6]widget.Clickable
	toasts     [3]widget.Clickable
	toaster    toast.Toaster
	sheetName  widget.Editor
	sheetEmail widget.Editor
	sheetSave  widget.Clickable
	playList   layout.List
	setList    layout.List
	now        time.Time
	// safe is the content's safe area, kept for the pages of the stack.
	safe layoutx.SafeArea
}

// New makes the gallery; systemDark is the platform's appearance.
func New(systemDark bool) *App {
	a := &App{systemDark: systemDark, catalog: i18n.MustLoad(localeFS, "locales/*.json")}
	faces := fonts.Join(inter.Collection(), instrumentserif.Collection(), jetbrainsmono.Collection(),
		vazirmatn.Collection(), notoemoji.Collection())
	a.style.Value, a.appearance.Value, a.lang.Value = "aurora", "system", "en"
	a.th = theme.New(a.look(), theme.WithFonts(faces...))
	a.tabs = nav.Tabs{Items: []nav.Item{
		{Icon: icon.Palette, Label: "Components"},
		{Icon: icon.Package, Label: "Sheets"},
		{Icon: icon.Settings, Label: "Settings"},
	}, Action: &a.add}
	a.scaffold = nav.Scaffold{Tabs: &a.tabs, ActionIcon: icon.Plus, Brand: a.brand, SidebarAction: a.sidebarAction}
	a.rows = make([]widget.Clickable, len(showcase.Sections))
	a.index.Axis, a.pageList.Axis, a.playList.Axis, a.setList.Axis = layout.Vertical, layout.Vertical, layout.Vertical, layout.Vertical
	a.indexPage = nav.PageFunc(a.indexLayout)
	a.stack.Reset(a.indexPage)
	a.stack.SwipeBack = true
	a.sheetName.SingleLine, a.sheetEmail.SingleLine = true, true
	return a
}

// look is the look the settings choose.
func (a *App) look() theme.Look {
	pair := theme.Aurora
	if a.style.Value == "paper" {
		pair = theme.Paper
	}
	look := pair.For(theme.Appearance(strings.TrimPrefix(a.appearance.Value, "system")).IsDark(a.systemDark))
	if a.style.Value == "aurora" {
		look.Type.Sans, look.Type.Mono = inter.Typeface, jetbrainsmono.Typeface
	}
	return look
}

// SetSystemDark follows the platform's appearance.
func (a *App) SetSystemDark(dark bool) { a.systemDark = dark }

// Configure sets the style ("aurora", "paper"), appearance ("system",
// "light", "dark") and language ("en", "fa") without taps: for
// screenshots.
func (a *App) Configure(style, appearance, lang string) {
	a.style.Value, a.appearance.Value, a.lang.Value = style, appearance, lang
}

// Select opens a tab; Push opens a component section (for screenshots).
func (a *App) Select(tab int) { a.tabs.Select(tab) }

// OpenSection pushes component section i.
func (a *App) OpenSection(i int) {
	a.section = i
	a.stack.Push(nav.PageFunc(a.sectionLayout))
}

// OpenSheet opens the demo sheet in presentation p.
func (a *App) OpenSheet(now time.Time, p sheet.Presentation) {
	a.sheet.Presentation, a.sheet.Title = p, a.th.T("New contact")
	a.sheet.Header = sheet.HeaderLeading
	if p == sheet.Card {
		a.sheet.Header = sheet.HeaderCentered
	}
	a.sheet.Open(now)
}

// OpenPlaces opens the modeless sheet with detents (peek, half, full).
func (a *App) OpenPlaces(now time.Time) {
	a.places.Presentation, a.places.Title = sheet.Bottom, a.th.T("Nearby")
	a.places.Detents, a.places.InitialDetent, a.places.Modeless = sheet.PeekHalfFull, 1, true
	a.places.Open(now)
}

// placesRows are the detent sheet's content: a freeze switch and places.
func (a *App) placesRows() []layout.Widget {
	th := a.th
	names := []string{"Harbour Café", "Old Library", "Botanical Garden", "Night Market", "Observatory", "Riverside Park"}
	hints := []string{"Coffee · 4 min", "Books · 9 min", "Park · 12 min", "Food · 15 min", "Science · 21 min", "Park · 25 min"}
	rows := []layout.Widget{
		func(gtx C) D {
			return kit.Group(th).Layout(gtx, kit.ToggleRow(th, &a.freeze, "Freeze the sheet", "It stays where it is until you unfreeze it").Layout)
		},
		layoutx.VGap(12),
	}
	var items []layout.Widget
	for i := range names {
		r := kit.ListRow(th, &a.placeRows[i], th.T(names[i]), th.T(hints[i]))
		r.Leading = kit.Tile(th, icon.Pin, th.Palette.ToneFor(names[i])).Layout
		r.Chevron = true
		items = append(items, r.Layout)
	}
	return append(rows, func(gtx C) D { return kit.Group(th).Layout(gtx, items...) })
}

// Layout draws a frame of the gallery in the window, safe being the
// system's insets.
func (a *App) Layout(gtx C, safe layoutx.SafeArea) D {
	a.now = gtx.Now
	a.th.SetLook(a.look())
	a.th.Language = a.catalog.Lookup(a.lang.Value)
	if a.lang.Value == "en" {
		a.th.Language = nil
	}
	gtx = a.th.Frame(gtx)
	a.update(gtx)
	th := a.th
	screen := func(gtx C) D {
		a.scaffold.HideTabBar = a.stack.Len() > 1 && a.tabs.Selected == 0
		return a.scaffold.Layout(gtx, th, safe, func(gtx C, in layoutx.SafeArea) D {
			switch a.tabs.Selected {
			case 1:
				return a.playground(gtx, in)
			case 2:
				return a.settings(gtx, in)
			}
			a.safe = in
			return a.stack.Layout(gtx)
		})
	}
	a.sheet.Behind(gtx, safe, screen)
	b := kit.Button(th, &a.sheetSave, "Save")
	b.FullWidth = true
	a.sheet.Layout(gtx, th, safe,
		func(gtx C) D {
			a.sheet.NoteFocus(gtx, &a.sheetName)
			return kit.Field(th, &a.sheetName, "Name", "Ada Lovelace").Layout(gtx)
		},
		layoutx.VGap(14),
		func(gtx C) D {
			a.sheet.NoteFocus(gtx, &a.sheetEmail)
			return kit.Field(th, &a.sheetEmail, "Email", "ada@example.com").Layout(gtx)
		},
		layoutx.VGap(20),
		b.Layout,
	)
	a.places.Layout(gtx, th, safe, a.placesRows()...)
	a.toaster.Layout(gtx, th, safe.Bottom+72)
	return D{Size: gtx.Constraints.Max}
}

func (a *App) update(gtx C) {
	a.tabs.Update(gtx)
	for i := range a.rows {
		if a.rows[i].Clicked(gtx) {
			a.OpenSection(i)
		}
	}
	if a.back.Clicked(gtx) || (!a.sheet.Visible() && a.stack.CanPop() && gesturex.Back(gtx)) {
		a.stack.Pop()
	}
	pres := []sheet.Presentation{sheet.Bottom, sheet.Card, sheet.Full, sheet.Dialog}
	for i := range pres {
		if a.open[i].Clicked(gtx) {
			a.OpenSheet(gtx.Now, pres[i])
		}
	}
	if a.open[4].Clicked(gtx) {
		a.OpenPlaces(gtx.Now)
	}
	if a.freeze.Update(gtx) {
		a.places.Frozen = a.freeze.Value
	}
	if a.sheetSave.Clicked(gtx) {
		a.sheet.Close(gtx.Now)
		a.toaster.Show(gtx.Now, a.th.T("Contact saved"), toast.Success)
	}
	if a.add.Clicked(gtx) {
		a.OpenSheet(gtx.Now, sheet.Auto)
	}
	kinds := []toast.Kind{toast.Info, toast.Success, toast.Error}
	texts := []string{"Copied to the clipboard", "Saved", "Could not reach the server"}
	for i := range a.toasts {
		if a.toasts[i].Clicked(gtx) {
			m := toast.Message{Text: a.th.T(texts[i]), Kind: kinds[i]}
			if i == 0 {
				m.Action = "Undo"
			}
			a.toaster.Push(gtx.Now, m)
		}
	}
	if a.reduce.Update(gtx) {
		animation.SetReduced(a.reduce.Value)
	}
}

func (a *App) indexLayout(gtx C) D {
	th := a.th
	draw.FillAll(gtx, th.Palette.Background)
	rows := make([]layout.Widget, len(showcase.Sections))
	icons := []icon.Icon{icon.Bolt, icon.Edit, icon.Filter, icon.User, icon.Activity, icon.Menu, icon.Bell, icon.Chat}
	for i, sec := range showcase.Sections {
		rows[i] = kit.NavRow(th, &a.rows[i], icons[i%len(icons)], th.Palette.Accent, sec.Title, sectionHint[sec.Title]).Layout
	}
	return a.index.Layout(gtx, 1, func(gtx C, _ int) D {
		return a.safeInset().Layout(gtx, func(gtx C) D {
			return layoutx.Stretch(gtx,
				th.Label(th.Type.Display, "uiext").Layout,
				layoutx.VGap(4),
				th.Muted("Themeable, localisable, composable widgets for Gio.").Layout,
				layoutx.VGap(18),
				func(gtx C) D { return kit.Group(th).Layout(gtx, rows...) },
			)
		})
	})
}

// brand is the gallery's mark in the rail and the sidebar.
func (a *App) brand(gtx C) D {
	th := a.th
	logo := kit.Logo(th, icon.Palette)
	logo.Size, logo.Glow = 40, false
	ts := th.Type.Title
	ts.Family = theme.Mono
	ts.Size = 22
	return layoutx.HStack(gtx, 12, logo.Layout, th.Text(ts, "uiext").Layout)
}

// sidebarAction is the sidebar's full-width "New contact" button.
func (a *App) sidebarAction(gtx C) D {
	b := kit.Button(a.th, &a.add, "New contact")
	b.Icon, b.FullWidth = icon.UserPlus, true
	return b.Layout(gtx)
}

var sectionHint = map[string]string{
	"Buttons": "Kinds, sizes, icons, press feedback", "Fields": "Labels, help, errors, search, areas",
	"Toggles": "Switches, segments, chips, checks, slider", "Identity": "Avatars, counts, tags, tiles",
	"Progress": "Spinner, rings, meters, levels", "Lists": "Rows, navigation rows, groups",
	"Feedback": "Banners and empty states", "Chat": "Bubbles, day separators, composer",
}

func (a *App) safeInset() layoutx.Inset {
	return layoutx.Inset{Top: a.safe.Top + 24, Bottom: a.safe.Bottom + 24, Start: 20, End: 20}
}

func (a *App) sectionLayout(gtx C) D {
	th := a.th
	draw.FillAll(gtx, th.Palette.Background)
	sec := showcase.Sections[a.section]
	bar := nav.Bar(th, sec.Title)
	bar.Back, bar.Centered, bar.SafeTop = &a.back, true, a.safe.Top
	bar.Background, bar.Divider = th.Palette.Background, true
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(bar.Layout),
		layout.Flexed(1, func(gtx C) D {
			return a.pageList.Layout(gtx, 1, func(gtx C, _ int) D {
				return layoutx.Inset{Top: 8, Bottom: a.safe.Bottom + 24, Start: 20, End: 20}.Layout(gtx, func(gtx C) D {
					a.showcase.Init()
					a.showcase.Update(gtx)
					return sec.Body(gtx, th, &a.showcase)
				})
			})
		}),
	)
}

func (a *App) playground(gtx C, in layoutx.SafeArea) D {
	th := a.th
	names := []string{"Bottom sheet", "Card sheet", "Full page", "Dialog", "Sheet with detents"}
	hints := []string{"Sized to its content; drag it down", "Pushes the screen back, as iOS does", "Rises over the whole window", "Centred, for wide windows", "Peek, half and full; can be frozen"}
	icons := []icon.Icon{icon.Down, icon.Card, icon.Upload, icon.Devices, icon.Pin}
	var rows []layout.Widget
	for i := range names {
		rows = append(rows, kit.NavRow(th, &a.open[i], icons[i], th.Palette.Accent, names[i], hints[i]).Layout)
	}
	return a.playList.Layout(gtx, 1, func(gtx C, _ int) D {
		return layoutx.Inset{Top: in.Top + 24, Bottom: in.Bottom + 24, Start: 20, End: 20}.Layout(gtx, func(gtx C) D {
			return layoutx.Stretch(gtx,
				th.Label(th.Type.Display, "Sheets").Layout,
				kit.Section(th, "Presentations").Layout,
				func(gtx C) D { return kit.Group(th).Layout(gtx, rows...) },
				kit.Section(th, "Toasts").Layout,
				func(gtx C) D {
					return layoutx.Wrap{Gap: 10, RowGap: 10}.Layout(gtx,
						kit.KindButton(th, &a.toasts[0], kit.Secondary, "Info").Layout,
						kit.KindButton(th, &a.toasts[1], kit.Secondary, "Success").Layout,
						kit.KindButton(th, &a.toasts[2], kit.Danger, "Error").Layout,
					)
				},
			)
		})
	})
}

func (a *App) settings(gtx C, in layoutx.SafeArea) D {
	th := a.th
	return a.setList.Layout(gtx, 1, func(gtx C, _ int) D {
		return layoutx.Inset{Top: in.Top + 24, Bottom: in.Bottom + 24, Start: 20, End: 20}.Layout(gtx, func(gtx C) D {
			return layoutx.Stretch(gtx,
				th.Label(th.Type.Display, "Settings").Layout,
				kit.Section(th, "Look").Layout,
				kit.Segmented(th, &a.style, kit.Segment{Key: "aurora", Label: "Aurora"}, kit.Segment{Key: "paper", Label: "Paper"}).Layout,
				layoutx.VGap(12),
				kit.Segmented(th, &a.appearance,
					kit.Segment{Key: "system", Label: "System"},
					kit.Segment{Key: "light", Label: "Light", Icon: icon.Sun},
					kit.Segment{Key: "dark", Label: "Dark", Icon: icon.Moon},
				).Layout,
				kit.Section(th, "Language").Layout,
				kit.Segmented(th, &a.lang, kit.Segment{Key: "en", Label: "English"}, kit.Segment{Key: "fa", Label: "فارسی"}).Layout,
				kit.Section(th, "Motion").Layout,
				func(gtx C) D {
					return kit.Group(th).Layout(gtx,
						kit.ToggleRow(th, &a.reduce, "Reduce motion", "Changes happen at once, without animation").Layout,
					)
				},
			)
		})
	})
}
