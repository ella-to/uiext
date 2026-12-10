package icon

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"gioui.org/f32"
)

// The SVG subset icons are written in: <path d>, <circle>, <ellipse>,
// <rect> (with rx), <line>, <polyline> and <polygon>, each stroked unless
// it has fill="currentColor". Path data supports every command (M L H V C
// S Q T A Z, absolute and relative), including compact arc flags.

type segment struct {
	cubic      bool
	c1, c2, to f32.Point
}

type subpath struct {
	start  f32.Point
	segs   []segment
	closed bool
}

type shape struct {
	fill  bool
	width float32 // stroke width in view box units; 0 is the icon's
	subs  []subpath
}

var (
	elemRe = regexp.MustCompile(`<(path|circle|ellipse|rect|line|polyline|polygon)\s([^>]*?)/?>`)
	attrRe = regexp.MustCompile(`([a-zA-Z-]+)\s*=\s*"([^"]*)"`)
)

// parseSVG reads icon markup into shapes.
func parseSVG(markup string) ([]shape, error) {
	var shapes []shape
	for _, m := range elemRe.FindAllStringSubmatch(markup, -1) {
		attrs := map[string]string{}
		for _, a := range attrRe.FindAllStringSubmatch(m[2], -1) {
			attrs[a[1]] = a[2]
		}
		num := func(k string) float32 { f, _ := strconv.ParseFloat(attrs[k], 32); return float32(f) }
		s := shape{fill: attrs["fill"] != "" && attrs["fill"] != "none"}
		if w, ok := attrs["stroke-width"]; ok {
			f, err := strconv.ParseFloat(w, 32)
			if err != nil {
				return nil, fmt.Errorf("icon: stroke-width %q", w)
			}
			s.width = float32(f)
		}
		switch m[1] {
		case "path":
			subs, err := parsePath(attrs["d"])
			if err != nil {
				return nil, err
			}
			s.subs = subs
		case "circle":
			s.subs = []subpath{ellipsePath(num("cx"), num("cy"), num("r"), num("r"))}
		case "ellipse":
			s.subs = []subpath{ellipsePath(num("cx"), num("cy"), num("rx"), num("ry"))}
		case "rect":
			rx := num("rx")
			if rx == 0 {
				rx = num("ry")
			}
			s.subs = []subpath{rectPath(num("x"), num("y"), num("width"), num("height"), rx)}
		case "line":
			s.subs = []subpath{{start: f32.Pt(num("x1"), num("y1")), segs: []segment{{to: f32.Pt(num("x2"), num("y2"))}}}}
		case "polyline", "polygon":
			pts, err := numbers(attrs["points"])
			if err != nil || len(pts) < 4 || len(pts)%2 != 0 {
				return nil, fmt.Errorf("icon: points %q", attrs["points"])
			}
			sp := subpath{start: f32.Pt(pts[0], pts[1]), closed: m[1] == "polygon"}
			for i := 2; i < len(pts); i += 2 {
				sp.segs = append(sp.segs, segment{to: f32.Pt(pts[i], pts[i+1])})
			}
			s.subs = []subpath{sp}
		}
		shapes = append(shapes, s)
	}
	if len(shapes) == 0 && strings.TrimSpace(markup) != "" {
		return nil, fmt.Errorf("icon: no shapes in %q", markup)
	}
	return shapes, nil
}

func numbers(s string) ([]float32, error) {
	var out []float32
	sc := scanner{s: s}
	for {
		sc.skip()
		if sc.i >= len(sc.s) {
			return out, nil
		}
		v, ok := sc.number()
		if !ok {
			return nil, fmt.Errorf("icon: bad number in %q", s)
		}
		out = append(out, v)
	}
}

func ellipsePath(cx, cy, rx, ry float32) subpath {
	sp := subpath{start: f32.Pt(cx+rx, cy), closed: true}
	for i := range 4 {
		sp.segs = append(sp.segs, arcSegments(cx, cy, rx, ry, 0, float64(i)*math.Pi/2, math.Pi/2)...)
	}
	return sp
}

func rectPath(x, y, w, h, r float32) subpath {
	r = min(r, w/2, h/2)
	if r <= 0 {
		return subpath{start: f32.Pt(x, y), closed: true, segs: []segment{
			{to: f32.Pt(x+w, y)}, {to: f32.Pt(x+w, y+h)}, {to: f32.Pt(x, y+h)},
		}}
	}
	sp := subpath{start: f32.Pt(x+r, y), closed: true}
	line := func(px, py float32) { sp.segs = append(sp.segs, segment{to: f32.Pt(px, py)}) }
	corner := func(cx, cy float32, a0 float64) {
		sp.segs = append(sp.segs, arcSegments(cx, cy, r, r, 0, a0, math.Pi/2)...)
	}
	line(x+w-r, y)
	corner(x+w-r, y+r, -math.Pi/2)
	line(x+w, y+h-r)
	corner(x+w-r, y+h-r, 0)
	line(x+r, y+h)
	corner(x+r, y+h-r, math.Pi/2)
	line(x, y+r)
	corner(x+r, y+r, math.Pi)
	return sp
}

// arcSegments approximates the arc of an ellipse (centre cx, cy, radii
// rx, ry, rotated phi) from angle a0 by da with cubic Béziers.
func arcSegments(cx, cy, rx, ry float32, phi, a0, da float64) []segment {
	n := max(1, int(math.Ceil(math.Abs(da)/(math.Pi/2))))
	step := da / float64(n)
	k := 4.0 / 3 * math.Tan(step/4)
	cosPhi, sinPhi := math.Cos(phi), math.Sin(phi)
	pt := func(ex, ey float64) f32.Point {
		return f32.Pt(cx+float32(ex*cosPhi-ey*sinPhi), cy+float32(ex*sinPhi+ey*cosPhi))
	}
	segs := make([]segment, 0, n)
	for i := range n {
		t1 := a0 + float64(i)*step
		t2 := t1 + step
		x1, y1 := float64(rx)*math.Cos(t1), float64(ry)*math.Sin(t1)
		x2, y2 := float64(rx)*math.Cos(t2), float64(ry)*math.Sin(t2)
		c1 := pt(x1-k*float64(rx)*math.Sin(t1), y1+k*float64(ry)*math.Cos(t1))
		c2 := pt(x2+k*float64(rx)*math.Sin(t2), y2-k*float64(ry)*math.Cos(t2))
		segs = append(segs, segment{cubic: true, c1: c1, c2: c2, to: pt(x2, y2)})
	}
	return segs
}

// endpointArc converts an SVG arc from p to q into Béziers (SVG 1.1,
// appendix F.6.5).
func endpointArc(p f32.Point, rx, ry, phiDeg float64, large, sweep bool, q f32.Point) []segment {
	if rx == 0 || ry == 0 || p == q {
		return []segment{{to: q}}
	}
	rx, ry = math.Abs(rx), math.Abs(ry)
	phi := phiDeg * math.Pi / 180
	cosPhi, sinPhi := math.Cos(phi), math.Sin(phi)
	dx, dy := float64(p.X-q.X)/2, float64(p.Y-q.Y)/2
	x1 := cosPhi*dx + sinPhi*dy
	y1 := -sinPhi*dx + cosPhi*dy
	if l := x1*x1/(rx*rx) + y1*y1/(ry*ry); l > 1 {
		rx, ry = rx*math.Sqrt(l), ry*math.Sqrt(l)
	}
	num := rx*rx*ry*ry - rx*rx*y1*y1 - ry*ry*x1*x1
	den := rx*rx*y1*y1 + ry*ry*x1*x1
	co := 0.0
	if den != 0 && num > 0 {
		co = math.Sqrt(num / den)
	}
	if large == sweep {
		co = -co
	}
	cxp, cyp := co*rx*y1/ry, -co*ry*x1/rx
	cx := cosPhi*cxp - sinPhi*cyp + float64(p.X+q.X)/2
	cy := sinPhi*cxp + cosPhi*cyp + float64(p.Y+q.Y)/2
	angle := func(ux, uy, vx, vy float64) float64 { return math.Atan2(ux*vy-uy*vx, ux*vx+uy*vy) }
	t1 := angle(1, 0, (x1-cxp)/rx, (y1-cyp)/ry)
	dt := angle((x1-cxp)/rx, (y1-cyp)/ry, (-x1-cxp)/rx, (-y1-cyp)/ry)
	if !sweep && dt > 0 {
		dt -= 2 * math.Pi
	} else if sweep && dt < 0 {
		dt += 2 * math.Pi
	}
	segs := arcSegments(float32(cx), float32(cy), float32(rx), float32(ry), phi, t1, dt)
	if len(segs) > 0 {
		segs[len(segs)-1].to = q // exact end, despite rounding
	}
	return segs
}

// scanner reads SVG path data.
type scanner struct {
	s string
	i int
}

func (sc *scanner) skip() {
	for sc.i < len(sc.s) && (sc.s[sc.i] == ' ' || sc.s[sc.i] == ',' || sc.s[sc.i] == '\t' || sc.s[sc.i] == '\n' || sc.s[sc.i] == '\r') {
		sc.i++
	}
}

func isCommand(c byte) bool { return strings.IndexByte("MmLlHhVvCcSsQqTtAaZz", c) >= 0 }

// number reads one number ("-1.5", ".5", "1e-3"); "1.5.5" is two.
func (sc *scanner) number() (float32, bool) {
	sc.skip()
	start := sc.i
	s := sc.s
	if sc.i < len(s) && (s[sc.i] == '+' || s[sc.i] == '-') {
		sc.i++
	}
	digits, dot := 0, false
	for sc.i < len(s) {
		c := s[sc.i]
		switch {
		case c >= '0' && c <= '9':
			digits++
		case c == '.' && !dot:
			dot = true
		default:
			goto exp
		}
		sc.i++
	}
exp:
	if digits > 0 && sc.i < len(s) && (s[sc.i] == 'e' || s[sc.i] == 'E') {
		j := sc.i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		if j < len(s) && s[j] >= '0' && s[j] <= '9' {
			for j < len(s) && s[j] >= '0' && s[j] <= '9' {
				j++
			}
			sc.i = j
		}
	}
	if digits == 0 {
		sc.i = start
		return 0, false
	}
	v, err := strconv.ParseFloat(s[start:sc.i], 32)
	return float32(v), err == nil
}

// flag reads an arc flag: a single 0 or 1, which may be followed directly
// by the next number ("a1 1 0 011 1").
func (sc *scanner) flag() (bool, bool) {
	sc.skip()
	if sc.i < len(sc.s) && (sc.s[sc.i] == '0' || sc.s[sc.i] == '1') {
		sc.i++
		return sc.s[sc.i-1] == '1', true
	}
	return false, false
}

// parsePath reads SVG path data.
func parsePath(d string) ([]subpath, error) {
	sc := scanner{s: d}
	var subs []subpath
	cur := -1
	var pos, start, lastCtrl f32.Point
	var cmd, prev byte
	add := func(s ...segment) {
		if cur < 0 {
			subs = append(subs, subpath{start: pos})
			cur = len(subs) - 1
		}
		subs[cur].segs = append(subs[cur].segs, s...)
	}
	nums := func(n int) ([]float32, error) {
		out := make([]float32, n)
		for k := range out {
			v, ok := sc.number()
			if !ok {
				return nil, fmt.Errorf("icon: path %q: want a number at %d", d, sc.i)
			}
			out[k] = v
		}
		return out, nil
	}
	for {
		sc.skip()
		if sc.i >= len(sc.s) {
			break
		}
		if c := sc.s[sc.i]; isCommand(c) {
			cmd = c
			sc.i++
		} else if cmd == 0 {
			return nil, fmt.Errorf("icon: path %q: no command", d)
		}
		rel := cmd >= 'a'
		at := func(x, y float32) f32.Point {
			if rel {
				return f32.Pt(pos.X+x, pos.Y+y)
			}
			return f32.Pt(x, y)
		}
		lower := cmd | 0x20
		switch lower {
		case 'm':
			v, err := nums(2)
			if err != nil {
				return nil, err
			}
			pos = at(v[0], v[1])
			start = pos
			subs = append(subs, subpath{start: pos})
			cur = len(subs) - 1
			cmd = 'L'
			if rel {
				cmd = 'l'
			}
			lastCtrl = pos
		case 'l':
			v, err := nums(2)
			if err != nil {
				return nil, err
			}
			pos = at(v[0], v[1])
			add(segment{to: pos})
			lastCtrl = pos
		case 'h':
			v, err := nums(1)
			if err != nil {
				return nil, err
			}
			if rel {
				pos.X += v[0]
			} else {
				pos.X = v[0]
			}
			add(segment{to: pos})
			lastCtrl = pos
		case 'v':
			v, err := nums(1)
			if err != nil {
				return nil, err
			}
			if rel {
				pos.Y += v[0]
			} else {
				pos.Y = v[0]
			}
			add(segment{to: pos})
			lastCtrl = pos
		case 'c':
			v, err := nums(6)
			if err != nil {
				return nil, err
			}
			c1, c2, to := at(v[0], v[1]), at(v[2], v[3]), at(v[4], v[5])
			add(segment{cubic: true, c1: c1, c2: c2, to: to})
			pos, lastCtrl = to, c2
		case 's':
			v, err := nums(4)
			if err != nil {
				return nil, err
			}
			c1 := pos
			if p := prev | 0x20; p == 'c' || p == 's' {
				c1 = pos.Mul(2).Sub(lastCtrl)
			}
			c2, to := at(v[0], v[1]), at(v[2], v[3])
			add(segment{cubic: true, c1: c1, c2: c2, to: to})
			pos, lastCtrl = to, c2
		case 'q', 't':
			var ctrl, to f32.Point
			if lower == 'q' {
				v, err := nums(4)
				if err != nil {
					return nil, err
				}
				ctrl, to = at(v[0], v[1]), at(v[2], v[3])
			} else {
				v, err := nums(2)
				if err != nil {
					return nil, err
				}
				ctrl = pos
				if p := prev | 0x20; p == 'q' || p == 't' {
					ctrl = pos.Mul(2).Sub(lastCtrl)
				}
				to = at(v[0], v[1])
			}
			// A quadratic as a cubic.
			c1 := pos.Add(ctrl.Sub(pos).Mul(2.0 / 3))
			c2 := to.Add(ctrl.Sub(to).Mul(2.0 / 3))
			add(segment{cubic: true, c1: c1, c2: c2, to: to})
			pos, lastCtrl = to, ctrl
		case 'a':
			v, err := nums(3)
			if err != nil {
				return nil, err
			}
			large, ok1 := sc.flag()
			sweep, ok2 := sc.flag()
			if !ok1 || !ok2 {
				return nil, fmt.Errorf("icon: path %q: bad arc flags at %d", d, sc.i)
			}
			e, err := nums(2)
			if err != nil {
				return nil, err
			}
			to := at(e[0], e[1])
			add(endpointArc(pos, float64(v[0]), float64(v[1]), float64(v[2]), large, sweep, to)...)
			pos, lastCtrl = to, to
		case 'z':
			if cur >= 0 {
				subs[cur].closed = true
			}
			pos, lastCtrl = start, start
			cur = -1
		}
		prev = cmd
	}
	// A control point on its curve's end gives the stroker a tangent of
	// no length, which it draws as a seam: move it a hair along the curve.
	for k := range subs {
		from := subs[k].start
		for i := range subs[k].segs {
			sg := &subs[k].segs[i]
			if sg.cubic {
				if coincide(sg.c1, from) {
					sg.c1 = from.Add(sg.c2.Sub(from).Mul(0.02))
				}
				if coincide(sg.c2, sg.to) {
					sg.c2 = sg.to.Add(sg.c1.Sub(sg.to).Mul(0.02))
				}
			}
			from = sg.to
		}
	}
	// A point drawn as "h.01" is a dot: give it a real length so it shows
	// with its round caps.
	for k := range subs {
		if len(subs[k].segs) == 1 && !subs[k].segs[0].cubic {
			if d := subs[k].segs[0].to.Sub(subs[k].start); d.X*d.X+d.Y*d.Y < 0.01 {
				subs[k].segs[0].to = subs[k].start.Add(f32.Pt(0.1, 0))
			}
		}
	}
	return subs, nil
}

func coincide(a, b f32.Point) bool {
	d := a.Sub(b)
	return d.X*d.X+d.Y*d.Y < 1e-6
}
