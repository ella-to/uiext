package icon

import (
	"image"
	"image/color"
	"sync"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// Symbols is implemented by hosts that draw the platform's own icons (on
// iOS, SF Symbols through UIImage), so icons look as in the system's
// apps. Icons with a Symbol name use it when the provider has it.
type Symbols interface {
	// Symbol draws the named symbol centred in a px × px square as
	// coverage, one byte a pixel; false when there is no such symbol. It
	// must be safe to call from any goroutine.
	Symbol(name string, px int) ([]byte, bool)
}

var symbols struct {
	sync.Mutex
	provider Symbols
	masks    map[symbolKey][]byte // nil value: no such symbol
	images   map[tintKey]paint.ImageOp
}

type symbolKey struct {
	name string
	px   int
}

type tintKey struct {
	symbolKey
	c color.NRGBA
}

// SetSymbols sets the platform symbol provider (nil: vector icons
// everywhere) and forgets the symbols drawn so far.
func SetSymbols(s Symbols) {
	symbols.Lock()
	defer symbols.Unlock()
	symbols.provider = s
	symbols.masks = map[symbolKey][]byte{}
	symbols.images = map[tintKey]paint.ImageOp{}
}

// drawSymbol draws the named symbol px square in c, reporting false when
// there is no provider or no such symbol.
func drawSymbol(gtx layout.Context, name string, px int, c color.NRGBA) bool {
	symbols.Lock()
	defer symbols.Unlock()
	if symbols.provider == nil || px <= 0 {
		return false
	}
	k := symbolKey{name, px}
	mask, seen := symbols.masks[k]
	if !seen {
		mask, _ = symbols.provider.Symbol(name, px)
		if len(mask) != px*px {
			mask = nil
		}
		symbols.masks[k] = mask
	}
	if mask == nil {
		return false
	}
	tk := tintKey{k, c}
	im, ok := symbols.images[tk]
	if !ok {
		img := image.NewNRGBA(image.Rect(0, 0, px, px))
		for i, a := range mask {
			img.Pix[4*i], img.Pix[4*i+1], img.Pix[4*i+2] = c.R, c.G, c.B
			img.Pix[4*i+3] = uint8(int(a) * int(c.A) / 255)
		}
		im = paint.NewImageOp(img)
		symbols.images[tk] = im
	}
	defer clip.Rect{Max: image.Pt(px, px)}.Push(gtx.Ops).Pop()
	im.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	return true
}
