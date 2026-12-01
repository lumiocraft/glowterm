// Package scenes holds pure, deterministic scene functions: colour = f(x, y, t).
// No state, no randomness at run time, so every frame is testable and exportable.
package scenes

import "math"

// RGB is one pixel.
type RGB struct{ R, G, B uint8 }

// Scene colours the pixel (x, y) of a w x h canvas at time t seconds.
type Scene struct {
	Name string
	Desc string
	At   func(x, y, w, h int, t float64, p Palette) RGB
}

// Palette is a dark-to-bright colour ramp.
type Palette struct {
	Name  string
	Stops []RGB
}

// Palettes available on the command line.
var Palettes = []Palette{
	{"amber", []RGB{{12, 8, 4}, {110, 62, 12}, {245, 158, 11}, {255, 236, 180}}},
	{"rust", []RGB{{12, 4, 2}, {110, 30, 12}, {225, 80, 30}, {255, 205, 150}}},
	{"toxic", []RGB{{1, 6, 1}, {10, 80, 10}, {120, 255, 0}, {230, 255, 120}}},
	{"ember", []RGB{{10, 2, 1}, {120, 20, 0}, {255, 100, 20}, {255, 230, 140}}},
	{"sand", []RGB{{10, 8, 5}, {95, 75, 42}, {212, 182, 122}, {250, 241, 222}}},
	{"mono", []RGB{{0, 0, 0}, {60, 60, 60}, {170, 170, 170}, {255, 255, 255}}},
}

// aliases keeps the 1.0.0 palette names working: those palettes were blue, purple or cyan.
var aliases = map[string]string{"aura": "amber", "neon": "rust", "ice": "sand"}

// Steps is how many flat color levels a ramp has. Colors do not blend smoothly.
const Steps = 8

// FindPalette returns the named palette.
func FindPalette(name string) (Palette, bool) {
	if a, ok := aliases[name]; ok {
		name = a
	}
	for _, p := range Palettes {
		if p.Name == name {
			return p, true
		}
	}
	return Palette{}, false
}

// Ramp maps v in 0..1 onto the palette.
func (p Palette) Ramp(v float64) RGB {
	if math.IsNaN(v) {
		v = 0
	}
	v = math.Max(0, math.Min(1, v))
	v = math.Floor(v*(Steps-1)+0.5) / (Steps - 1) // snap to one of Steps solid levels
	f := v * float64(len(p.Stops)-1)
	i := int(f)
	if i >= len(p.Stops)-1 {
		return p.Stops[len(p.Stops)-1]
	}
	k := f - float64(i)
	a, b := p.Stops[i], p.Stops[i+1]
	m := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*k) }
	return RGB{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B)}
}

func hash(n int) float64 {
	x := uint32(n)*2654435761 + 0x9e3779b9
	x ^= x >> 15
	x *= 2246822519
	x ^= x >> 13
	return float64(x%100000) / 100000
}

// All scenes in menu order.
var All = []Scene{
	{"aurora", "slow northern-lights ribbons", aurora},
	{"rain", "rain falling in columns", rain},
	{"embers", "sparks drifting upward", embers},
	{"grid", "synthwave horizon and moving floor grid", grid},
	{"plasma", "classic demoscene plasma, dark and glowing", plasma},
	{"rings", "rings expanding from the centre", rings},
}

// Find returns the named scene.
func Find(name string) (Scene, bool) {
	for _, s := range All {
		if s.Name == name {
			return s, true
		}
	}
	return Scene{}, false
}

func aurora(x, y, w, h int, t float64, p Palette) RGB {
	fx, fy := float64(x)/float64(w), float64(y)/float64(h)
	band := 0.0
	for k := 0; k < 3; k++ {
		c := 0.3 + 0.1*float64(k) + 0.12*math.Sin(fx*(3+float64(k))+t*(0.25+0.1*float64(k))+float64(k)*2)
		d := math.Abs(fy - c)
		band += math.Exp(-d*d*60) * (0.55 + 0.45*math.Sin(fx*9+t*0.6+float64(k)))
	}
	star := 0.0
	if hash(x*131+y*977) > 0.995 {
		star = 0.5 + 0.5*math.Sin(t*2+float64(x))
	}
	return p.Ramp(math.Min(1, band*0.8+star*0.7))
}

func rain(x, y, w, h int, t float64, p Palette) RGB {
	speed := 6 + 14*hash(x*7)
	length := 5 + 10*hash(x*13)
	pos := math.Mod(t*speed+hash(x*3)*float64(h), float64(h)+length)
	d := pos - float64(y)
	if d < 0 || d > length {
		return p.Ramp(0)
	}
	v := 1 - d/length
	if d < 1 {
		return p.Ramp(1)
	}
	return p.Ramp(0.15 + 0.7*v*v)
}

func embers(x, y, w, h int, t float64, p Palette) RGB {
	v := 0.0
	for k := 0; k < 3; k++ {
		col := int(hash(x*17+k*101) * 1000)
		_ = col
		sp := 1.5 + 4*hash(x*31+k)
		py := float64(h) - math.Mod(t*sp+hash(x*5+k*7)*float64(h), float64(h)+4)
		if int(py) == y && hash(x*19+k*3) > 0.55 {
			v = math.Max(v, 0.4+0.6*float64(h-y)/float64(h))
			v = math.Max(v, 0.5+0.5*math.Sin(t*5+float64(x)))
		}
	}
	glow := math.Pow(float64(y)/float64(h), 4) * 0.25
	return p.Ramp(math.Min(1, v+glow))
}

func grid(x, y, w, h int, t float64, p Palette) RGB {
	hor := h * 55 / 100
	if y < hor {
		d := float64(hor-y) / float64(hor)
		sun := math.Hypot(float64(x-w/2)/float64(w)*2.4, float64(y-hor/2)/float64(hor)*1.6)
		v := 0.1 * d
		if sun < 0.45 {
			if math.Mod(float64(y)+t*2, 4) < 3 || y < hor/2 {
				v = 0.85 - sun
			}
		}
		return p.Ramp(v)
	}
	d := float64(y-hor+1) / float64(h-hor)
	z := 1 / d
	zz := math.Mod(z*0.8-t*1.5, 1)
	cx := (float64(x) - float64(w)/2) / (float64(w) / 2) * z * 0.6
	xx := math.Mod(math.Abs(cx)*3, 1)
	line := math.Max(math.Exp(-zz*zz*40), math.Exp(-math.Min(xx, 1-xx)*math.Min(xx, 1-xx)*300))
	return p.Ramp(math.Min(1, 0.05+line*(0.9-0.5*d*0.0)*math.Min(1, 1.2/z+0.3)))
}

func plasma(x, y, w, h int, t float64, p Palette) RGB {
	fx, fy := float64(x)/float64(w)*6, float64(y)/float64(h)*6
	v := math.Sin(fx+t*0.8) + math.Sin(fy*1.3-t*0.6) + math.Sin((fx+fy)*0.7+t*0.5) + math.Sin(math.Hypot(fx-3, fy-3)*1.4-t)
	v = (v + 4) / 8
	return p.Ramp(v * v * 1.1)
}

func rings(x, y, w, h int, t float64, p Palette) RGB {
	cx, cy := float64(w)/2, float64(h)/2
	d := math.Hypot((float64(x)-cx)/2, float64(y)-cy) / math.Max(cx/2, cy)
	v := 0.0
	for k := 0; k < 4; k++ {
		r := math.Mod(t*0.25+float64(k)/4, 1)
		v += math.Exp(-math.Pow((d-r)*14, 2)) * (1 - r)
	}
	return p.Ramp(math.Min(1, v+0.04))
}
