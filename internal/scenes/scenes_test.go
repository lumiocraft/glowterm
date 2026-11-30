package scenes

import (
	"math"
	"testing"
)

func TestEverySceneEveryPaletteIsDeterministicAndLit(t *testing.T) {
	for _, s := range All {
		for _, p := range Palettes {
			lit := 0
			var sum int
			for y := 0; y < 24; y++ {
				for x := 0; x < 60; x++ {
					a := s.At(x, y, 60, 24, 3.7, p)
					b := s.At(x, y, 60, 24, 3.7, p)
					if a != b {
						t.Fatalf("%s/%s not deterministic", s.Name, p.Name)
					}
					v := int(a.R) + int(a.G) + int(a.B)
					sum += v
					if v > 150 {
						lit++
					}
				}
			}
			if lit < 5 {
				t.Errorf("%s/%s: only %d lit pixels", s.Name, p.Name, lit)
			}
			if sum == 0 {
				t.Errorf("%s/%s is black", s.Name, p.Name)
			}
		}
	}
}

func TestScenesMoveOverTime(t *testing.T) {
	for _, s := range All {
		diff := 0
		p := Palettes[0]
		for y := 0; y < 24; y++ {
			for x := 0; x < 60; x++ {
				if s.At(x, y, 60, 24, 1, p) != s.At(x, y, 60, 24, 2.3, p) {
					diff++
				}
			}
		}
		if diff < 20 {
			t.Errorf("%s barely moves: %d pixels differ", s.Name, diff)
		}
	}
}

func TestTinyAndHugeCanvasesDoNotPanic(t *testing.T) {
	for _, s := range All {
		for _, dim := range [][2]int{{1, 1}, {2, 2}, {500, 200}} {
			s.At(0, 0, dim[0], dim[1], 0, Palettes[1])
			s.At(dim[0]-1, dim[1]-1, dim[0], dim[1], 1e6, Palettes[2])
			s.At(dim[0]/2, dim[1]/2, dim[0], dim[1], math.NaN(), Palettes[3])
		}
	}
}

func TestRampBounds(t *testing.T) {
	p := Palettes[0]
	if p.Ramp(-5) != p.Stops[0] || p.Ramp(9) != p.Stops[len(p.Stops)-1] || p.Ramp(math.NaN()) != p.Stops[0] {
		t.Fatal("ramp must clamp")
	}
}
