package shot

import (
	"os"
	"strings"
	"testing"

	"gioui.org/layout"

	"ella.to/uiext/draw"
	"ella.to/uiext/examples/gallery/showcase"
	"ella.to/uiext/fonts"
	"ella.to/uiext/fonts/instrumentserif"
	"ella.to/uiext/fonts/inter"
	"ella.to/uiext/fonts/jetbrainsmono"
	"ella.to/uiext/fonts/notoemoji"
	"ella.to/uiext/fonts/vazirmatn"
	"ella.to/uiext/i18n"
	"ella.to/uiext/layoutx"
	"ella.to/uiext/theme"
)

// Themes are the looks screenshots are taken in, with their fonts.
func themes() map[string]*theme.Theme {
	faces := fonts.Join(inter.Collection(), instrumentserif.Collection(), jetbrainsmono.Collection(),
		vazirmatn.Collection(), notoemoji.Collection())
	out := map[string]*theme.Theme{}
	for name, mk := range theme.Looks() {
		look := mk()
		if strings.HasPrefix(name, "aurora") {
			look.Type.Sans, look.Type.Mono = inter.Typeface, jetbrainsmono.Typeface
		}
		out[name] = theme.New(look, theme.WithFonts(faces...))
	}
	return out
}

func TestShowcase(t *testing.T) {
	dir := os.Getenv("SHOT_DIR")
	if dir == "" {
		t.Skip("set SHOT_DIR to render")
	}
	only := os.Getenv("SHOT_ONLY")
	fa := i18n.New("fa", "فارسی", true, map[string]string{
		"Buttons": "دکمه‌ها", "Save changes": "ذخیره تغییرات", "Toggles": "کلیدها", "Notifications": "اعلان‌ها",
		"Chat": "گفتگو", "Today": "امروز", "Message": "پیام",
	})
	for name, th := range themes() {
		for _, sec := range showcase.Sections {
			if only != "" && !strings.Contains(only, sec.Title) {
				continue
			}
			for _, rtl := range []bool{false, true} {
				if rtl && sec.Title != "Toggles" && sec.Title != "Chat" && sec.Title != "Buttons" {
					continue
				}
				th.Language = nil
				suffix := ""
				if rtl {
					th.Language, suffix = fa, "-rtl"
				}
				var st showcase.State
				img, err := Render(400, 560, 2, func(gtx layout.Context) layout.Dimensions {
					gtx = th.Frame(gtx)
					draw.FillAll(gtx, th.Palette.Background)
					return layoutx.Inset{Top: 4, Start: 20, End: 20}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return showcase.SectionLayout(gtx, th, &st, sec)
					})
				})
				if err != nil {
					t.Fatal(err)
				}
				if err := Save(dir+"/"+name+"-"+strings.ToLower(sec.Title)+suffix+".png", img); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}
