package theme

import (
	"image/color"
	"testing"

	"ella.to/uiext/draw"
	"ella.to/uiext/i18n"
)

func TestLooksComplete(t *testing.T) {
	for name, mk := range Looks() {
		l := mk()
		p := l.Palette
		if l.Name != name {
			t.Errorf("%s: Name %q", name, l.Name)
		}
		for role, c := range map[string]color.NRGBA{
			"Background": p.Background, "Surface": p.Surface, "Card": p.Card, "Field": p.Field,
			"Text": p.Text, "Muted": p.Muted, "Primary": p.Primary, "OnPrimary": p.OnPrimary,
			"Accent": p.Accent, "Border": p.Border, "Scrim": p.Scrim,
		} {
			if c.A == 0 {
				t.Errorf("%s: %s is transparent", name, role)
			}
		}
		if l.Feel.ControlHeight == 0 || l.Feel.FingerSize == 0 {
			t.Errorf("%s: feel sizes unset", name)
		}
		if l.Type.Body.Size == 0 || l.Type.Label.Size == 0 {
			t.Errorf("%s: type sizes unset", name)
		}
		if p.Dark != draw.IsDark(p.Background) {
			t.Errorf("%s: Dark=%v but background reads otherwise", name, p.Dark)
		}
		if draw.IsDark(p.Text) == draw.IsDark(p.Background) {
			t.Errorf("%s: text does not contrast with the background", name)
		}
	}
}

func TestToneForStable(t *testing.T) {
	p := AuroraDark().Palette
	if p.ToneFor("alice") != p.ToneFor("alice") {
		t.Error("ToneFor not stable")
	}
	if p.AvatarFor("bob").IsZero() {
		t.Error("AvatarFor empty")
	}
	if p.Tone("danger") != p.Danger {
		t.Error("Tone(danger)")
	}
}

func TestThemeLanguage(t *testing.T) {
	fa := i18n.New("fa", "فارسی", true, map[string]string{"Save": "ذخیره"})
	th := New(PaperLight(), WithLanguage(fa))
	if th.T("Save") != "ذخیره" || !th.RTL() {
		t.Error("theme language not applied")
	}
	if th.Label(th.Type.Label, "Save").Text != "ذخیره" || th.Text(th.Type.Label, "Save").Text != "Save" {
		t.Error("Label translates, Text does not")
	}
	th.SetLook(PaperDark())
	if !th.Palette.Dark || th.Language != fa {
		t.Error("SetLook must keep the language")
	}
	if m := th.Material(); m.Fg != th.Palette.Text || m.Shaper != th.Shaper {
		t.Error("material theme out of step")
	}
}

func TestAppearance(t *testing.T) {
	if !System.IsDark(true) || System.IsDark(false) || !Dark.IsDark(false) || Light.IsDark(true) {
		t.Error("Appearance.IsDark")
	}
}
