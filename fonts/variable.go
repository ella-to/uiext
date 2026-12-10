package fonts

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"gioui.org/font"
	"gioui.org/font/opentype"
	fontapi "github.com/go-text/typesetting/font"
	ot "github.com/go-text/typesetting/font/opentype"
)

// A variable font holds every weight in one file, along a "wght" axis.
// Gio's faces always draw a variable font's default instance, so bold
// text in it draws regular. WithWeight picks the instance at a weight
// instead, without patching Gio: it wraps the face and sets the font's
// variation each time Gio asks for it.

var wght = ot.MustNewTag("wght")

// weighted is a face drawn at one instance of a variable font.
type weighted struct {
	base font.Face
	vars []fontapi.Variation
}

// Face implements font.Face.
func (w weighted) Face() *fontapi.Face {
	f := w.base.Face()
	f.SetVariations(w.vars)
	return f
}

// WithWeight returns face at weight w: for a variable font with a weight
// axis, its instance at that weight (CSS weights: Normal is 400, Bold 700).
// For other fonts it changes nothing.
//
// Gio's shaper tells faces apart by their parsed font, so faces of one
// font registered at several weights must each come from their own parse:
// use Instance or LoadVariable, which do that.
func WithWeight(face font.Face, w font.Weight) font.Face {
	return weighted{base: face, vars: []fontapi.Variation{{Tag: wght, Value: float32(400 + int(w))}}}
}

// Instance parses data and returns the font's instance at weight w (see
// WithWeight): a face of its own, which a shaper can hold beside the
// font's other instances.
func Instance(data []byte, w font.Weight) (font.Face, error) {
	face, err := opentype.Parse(data)
	if err != nil {
		return nil, err
	}
	return WithWeight(face, w), nil
}

// IsVariable reports whether face has a weight axis.
func IsVariable(face font.Face) bool {
	return len(WithWeight(face, font.Bold).Face().Coords()) > 0
}

// LoadVariable parses a variable font and registers it under typeface at
// each of weights (Weights when nil), each its own instance. A font
// without a weight axis is registered at every weight as it is (see
// AtWeights), so it still fills in its script in bold text.
func LoadVariable(data []byte, typeface font.Typeface, style font.Style, weights []font.Weight) ([]font.FontFace, error) {
	if weights == nil {
		weights = Weights
	}
	face, err := opentype.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("fonts: %s: %w", typeface, err)
	}
	base := font.FontFace{Font: font.Font{Typeface: typeface, Style: style}, Face: face}
	if !IsVariable(face) {
		return AtWeights([]font.FontFace{base}, weights), nil
	}
	out := make([]font.FontFace, 0, len(weights))
	for _, w := range weights {
		inst, err := Instance(data, w)
		if err != nil {
			return nil, fmt.Errorf("fonts: %s: %w", typeface, err)
		}
		f := base
		f.Font.Weight = w
		f.Face = inst
		out = append(out, f)
	}
	return out, nil
}

// MustLoadVariable is LoadVariable for embedded fonts: it panics on error.
func MustLoadVariable(data []byte, typeface font.Typeface, style font.Style, weights []font.Weight) []font.FontFace {
	out, err := LoadVariable(data, typeface, style, weights)
	if err != nil {
		panic(err)
	}
	return out
}

// System loads the platform's own interface font under typeface, at
// every weight, so text looks as in the system's apps: SF Pro on iOS and
// macOS, Roboto on Android. They are variable fonts (older Androids have a
// file per weight). Elsewhere (the web, Linux, Windows) it returns nil:
// fall back to embedded fonts. Put it first in the collection to make it
// the default (theme.WithSystemFonts), or name typeface in the look's
// Typography.
func System(typeface font.Typeface) []font.FontFace {
	switch runtime.GOOS {
	case "ios":
		return variableFile(typeface, "/System/Library/Fonts/Core/SFUI.ttf", "/System/Library/Fonts/CoreUI/SFUI.ttf")
	case "darwin":
		return variableFile(typeface, "/System/Library/Fonts/SFNS.ttf")
	case "android":
		if ff := variableFile(typeface, "/system/fonts/Roboto-Regular.ttf"); len(ff) > 1 {
			return ff
		}
		return staticFiles(typeface, "/system/fonts", map[font.Weight]string{
			font.Normal: "Roboto-Regular.ttf", font.Medium: "Roboto-Medium.ttf",
			font.Bold: "Roboto-Bold.ttf", font.Black: "Roboto-Black.ttf",
		})
	}
	return nil
}

// variableFile loads the first of paths that exists.
func variableFile(typeface font.Typeface, paths ...string) []font.FontFace {
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		face, err := opentype.Parse(b)
		if err != nil {
			continue
		}
		if !IsVariable(face) {
			return []font.FontFace{{Font: font.Font{Typeface: typeface}, Face: face}}
		}
		out := make([]font.FontFace, 0, len(Weights))
		for _, w := range Weights {
			if inst, err := Instance(b, w); err == nil {
				out = append(out, font.FontFace{Font: font.Font{Typeface: typeface, Weight: w}, Face: inst})
			}
		}
		return out
	}
	return nil
}

// staticFiles loads a family made of a file per weight.
func staticFiles(typeface font.Typeface, dir string, files map[font.Weight]string) []font.FontFace {
	var out []font.FontFace
	for w, name := range files {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		if face, err := opentype.Parse(b); err == nil {
			out = append(out, font.FontFace{Font: font.Font{Typeface: typeface, Weight: w}, Face: face})
		}
	}
	return out
}
