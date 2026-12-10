package fonts_test

import (
	"runtime"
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

func TestVariableWeights(t *testing.T) {
	faces := vazirmatn.Collection()
	var regular, bold font.Face
	for _, f := range faces {
		switch f.Font.Weight {
		case font.Normal:
			regular = f.Face
		case font.Bold:
			bold = f.Face
		}
	}
	if regular == nil || bold == nil {
		t.Fatal("Vazirmatn lacks a regular or a bold face")
	}
	if !fonts.IsVariable(regular) {
		t.Fatal("Vazirmatn should be a variable font")
	}
	// The bold instance's glyph for "ب" is wider than the regular one's.
	gid := func(f font.Face) (advance float32) {
		face := f.Face()
		g, ok := face.NominalGlyph('ب')
		if !ok {
			t.Fatal("no glyph for ب")
		}
		return face.HorizontalAdvance(g)
	}
	if r, b := gid(regular), gid(bold); b <= r {
		t.Errorf("bold advance %v is not wider than regular %v: the weight is not applied", b, r)
	}
}

func TestSystemFonts(t *testing.T) {
	faces := fonts.System("System")
	if runtime.GOOS == "darwin" && len(faces) == 0 {
		t.Skip("no SF Pro at the usual path on this Mac")
	}
	for _, f := range faces {
		if f.Font.Typeface != "System" {
			t.Errorf("system face registered as %q", f.Font.Typeface)
		}
	}
}
