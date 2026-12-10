package fonts_test

import (
	"testing"

	"gioui.org/font"

	"ella.to/uiext/fonts"
	"ella.to/uiext/fonts/instrumentserif"
	"ella.to/uiext/fonts/inter"
	"ella.to/uiext/fonts/jetbrainsmono"
	"ella.to/uiext/fonts/notoemoji"
	"ella.to/uiext/fonts/vazirmatn"
)

func TestCollectionsParse(t *testing.T) {
	for name, c := range map[string]struct {
		faces    []font.FontFace
		typeface font.Typeface
		n        int
	}{
		"inter":           {inter.Collection(), inter.Typeface, 4},
		"instrumentserif": {instrumentserif.Collection(), instrumentserif.Typeface, 2},
		"jetbrainsmono":   {jetbrainsmono.Collection(), jetbrainsmono.Typeface, 2},
		"notoemoji":       {notoemoji.Collection(), notoemoji.Typeface, 6},
		"vazirmatn":       {vazirmatn.Collection(), vazirmatn.Typeface, 6},
	} {
		if len(c.faces) != c.n {
			t.Errorf("%s: %d faces, want %d", name, len(c.faces), c.n)
		}
		for _, f := range c.faces {
			if f.Font.Typeface != c.typeface || f.Face == nil {
				t.Errorf("%s: bad face %+v", name, f.Font)
			}
		}
	}
	if n := len(fonts.Join(inter.Collection(), notoemoji.Collection())); n != 10 {
		t.Errorf("Join: %d", n)
	}
}
