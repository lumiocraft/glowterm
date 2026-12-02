// Glowterm: dark terminal screensaver scenes. No dependencies.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/lumiocraft/glowterm/internal/scenes"
)

var version = "1.0.1"

// frame draws one canvas (w columns, h pixel rows; two pixel rows per text row).
func frame(sb *strings.Builder, s scenes.Scene, p scenes.Palette, w, h int, t float64) {
	sb.WriteString("\x1b[H")
	for y := 0; y < h; y += 2 {
		for x := 0; x < w; x++ {
			a := s.At(x, y, w, h, t, p)
			b := a
			if y+1 < h {
				b = s.At(x, y+1, w, h, t, p)
			}
			fmt.Fprintf(sb, "\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm\u2580", a.R, a.G, a.B, b.R, b.G, b.B)
		}
		sb.WriteString("\x1b[0m")
		if y+2 < h {
			sb.WriteString("\r\n")
		}
	}
}

func rasterize(s scenes.Scene, p scenes.Palette, w, h int, t float64, cell int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w*cell, h*cell))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := s.At(x, y, w, h, t, p)
			for dy := 0; dy < cell; dy++ {
				for dx := 0; dx < cell; dx++ {
					img.SetRGBA(x*cell+dx, y*cell+dy, color.RGBA{c.R, c.G, c.B, 255})
				}
			}
		}
	}
	return img
}

func main() {
	var (
		sceneName = flag.String("scene", "aurora", "scene name, or 'all' to cycle (see --list)")
		palName   = flag.String("palette", "amber", "amber, rust, toxic, ember, sand, mono (aura, neon, ice still work)")
		fps       = flag.Int("fps", 24, "frames per second (5..60)")
		speed     = flag.Float64("speed", 1, "animation speed multiplier")
		duration  = flag.Float64("duration", 0, "stop after this many seconds (0 = until Ctrl+C)")
		cycle     = flag.Float64("cycle", 20, "seconds per scene with --scene all")
		width     = flag.Int("width", 0, "columns (default: terminal width)")
		height    = flag.Int("height", 0, "text rows (default: terminal height)")
		list      = flag.Bool("list", false, "list scenes and palettes")
		expPNG    = flag.String("export-png", "", "write one frame to this PNG and exit")
		expGIF    = flag.String("export-gif", "", "write a short loop to this GIF and exit")
		ver       = flag.Bool("version", false, "print the version")
	)
	flag.Parse()
	if *ver {
		fmt.Println("Glowterm", version)
		return
	}
	if *list {
		for _, s := range scenes.All {
			fmt.Printf("%-8s %s\n", s.Name, s.Desc)
		}
		var names []string
		for _, p := range scenes.Palettes {
			names = append(names, p.Name)
		}
		fmt.Println("palettes:", strings.Join(names, ", "))
		return
	}
	pal, ok := scenes.FindPalette(*palName)
	if !ok {
		fatal("unknown palette " + *palName + " (try --list)")
	}
	var sc scenes.Scene
	if *sceneName != "all" {
		if sc, ok = scenes.Find(*sceneName); !ok {
			fatal("unknown scene " + *sceneName + " (try --list)")
		}
	}
	if *fps < 5 {
		*fps = 5
	}
	if *fps > 60 {
		*fps = 60
	}
	if *expPNG != "" || *expGIF != "" {
		if *sceneName == "all" {
			sc = scenes.All[0]
		}
		export(sc, pal, *expPNG, *expGIF, *speed)
		return
	}
	if !isTerminal(os.Stdout) {
		fatal("stdout is not a terminal, so there is nothing to animate. Run glowterm in a terminal, or use --export-png / --export-gif")
	}
	w, h := termSize()
	if *width > 0 {
		w = *width
	}
	if *height > 0 {
		h = *height
	}
	h *= 2
	if w < 4 || h < 4 {
		fatal("terminal too small")
	}
	restore := enterTerminal()
	defer restore()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	start := time.Now()
	tick := time.NewTicker(time.Second / time.Duration(*fps))
	defer tick.Stop()
	var sb strings.Builder
	ticks := 0
	for {
		select {
		case <-sig:
			restore()
			return
		case now := <-tick.C:
			el := now.Sub(start).Seconds()
			if *duration > 0 && el > *duration {
				restore()
				return
			}
			// Follow window resizes about once a second (not when the size is fixed by flags).
			ticks++
			if ticks%*fps == 0 && *width == 0 && *height == 0 {
				if nw, nh := termSize(); nw != w || nh*2 != h {
					w, h = nw, nh*2
					out.WriteString("\x1b[2J")
					if w < 4 || h < 4 {
						continue
					}
				}
			}
			cur := sc
			if *sceneName == "all" {
				cur = scenes.All[int(el / *cycle)%len(scenes.All)]
			}
			sb.Reset()
			frame(&sb, cur, pal, w, h, el**speed)
			out.WriteString(sb.String())
			out.Flush()
		}
	}
}

func export(sc scenes.Scene, pal scenes.Palette, pngPath, gifPath string, speed float64) {
	const w, h, cell = 80, 40, 6
	if pngPath != "" {
		f, err := os.Create(pngPath)
		check(err)
		check(png.Encode(f, rasterize(sc, pal, w, h, 4*speed, cell)))
		check(f.Close())
	}
	if gifPath != "" {
		var pl color.Palette
		for i := 0; i < 64; i++ {
			c := pal.Ramp(float64(i) / 63)
			pl = append(pl, color.RGBA{c.R, c.G, c.B, 255})
		}
		g := &gif.GIF{LoopCount: 0}
		for i := 0; i < 60; i++ {
			src := rasterize(sc, pal, w, h, float64(i)/20*speed, cell)
			dst := image.NewPaletted(src.Bounds(), pl)
			for y := 0; y < src.Bounds().Dy(); y++ {
				for x := 0; x < src.Bounds().Dx(); x++ {
					dst.Set(x, y, src.At(x, y))
				}
			}
			g.Image = append(g.Image, dst)
			g.Delay = append(g.Delay, 5)
		}
		f, err := os.Create(gifPath)
		check(err)
		check(gif.EncodeAll(f, g))
		check(f.Close())
	}
}

// isTerminal reports whether f is a character device (a console), so output
// piped to a file or another program does not get raw escape codes.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func check(err error) {
	if err != nil {
		fatal(err.Error())
	}
}

func fatal(m string) {
	fmt.Fprintln(os.Stderr, "glowterm:", m)
	os.Exit(1)
}

func enterTerminal() func() {
	enableVT()
	fmt.Print("\x1b[?1049h\x1b[?25l\x1b[2J")
	done := false
	return func() {
		if !done {
			done = true
			fmt.Print("\x1b[0m\x1b[?25h\x1b[?1049l")
		}
	}
}
