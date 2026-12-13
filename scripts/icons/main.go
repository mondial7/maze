// Command icons draws the app icons (SVG and PNG) from one shape: a spiral corridor with the
// player and a goal. Run: go run ./scripts/icons
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"strings"
)

type palette struct{ bg, path, player, goal color.RGBA }

var (
	ink   = color.RGBA{0x1b, 0x22, 0x20, 0xff}
	paper = color.RGBA{0xf3, 0xef, 0xe6, 0xff}
	orng  = color.RGBA{0xf2, 0x5c, 0x2a, 0xff}
	gold  = color.RGBA{0xf5, 0xc5, 0x3a, 0xff}
)

// The corridor on a 5x5 grid: a spiral from the outside in.
var spiral = [][2]int{{0, 0}, {0, 1}, {0, 2}, {0, 3}, {0, 4}, {1, 4}, {2, 4}, {3, 4}, {4, 4}, {4, 3}, {4, 2}, {4, 1}, {4, 0}, {3, 0}, {2, 0}, {2, 1}, {2, 2}}

const size, cell, off = 512.0, 64.0, 96.0

func cellRect(rc [2]int) (x, y float64) { return off + float64(rc[1])*cell, off + float64(rc[0])*cell }

func svg(p palette, maskable bool) string {
	var b strings.Builder
	hex := func(c color.RGBA) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }
	rx := 112.0
	if maskable {
		rx = 0
	}
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><rect width="512" height="512" rx="%g" fill="%s"/>`, rx, hex(p.bg))
	for _, rc := range spiral {
		x, y := cellRect(rc)
		fmt.Fprintf(&b, `<rect x="%g" y="%g" width="%g" height="%g" fill="%s"/>`, x, y, cell, cell, hex(p.path))
	}
	gx, gy := cellRect([2]int{0, 0})
	fmt.Fprintf(&b, `<polygon points="%g,%g %g,%g %g,%g %g,%g" fill="%s"/>`, gx+32, gy+12, gx+52, gy+32, gx+32, gy+52, gx+12, gy+32, hex(p.goal))
	px, py := cellRect([2]int{2, 2})
	fmt.Fprintf(&b, `<circle cx="%g" cy="%g" r="22" fill="%s"/></svg>`, px+32, py+32, hex(p.player))
	return b.String()
}

func raster(p palette, px int, maskable bool) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, px, px))
	s := float64(px) / size
	rx := 112.0
	if maskable {
		rx = 0
	}
	for y := 0; y < px; y++ {
		for x := 0; x < px; x++ {
			fx, fy := (float64(x)+0.5)/s, (float64(y)+0.5)/s
			if !insideRounded(fx, fy, rx) {
				continue
			}
			c := p.bg
			for _, rc := range spiral {
				cx, cy := cellRect(rc)
				if fx >= cx && fx < cx+cell && fy >= cy && fy < cy+cell {
					c = p.path
				}
			}
			gx, gy := cellRect([2]int{0, 0})
			if math.Abs(fx-(gx+32))+math.Abs(fy-(gy+32)) <= 20 {
				c = p.goal
			}
			ppx, ppy := cellRect([2]int{2, 2})
			if math.Hypot(fx-(ppx+32), fy-(ppy+32)) <= 22 {
				c = p.player
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func insideRounded(x, y, r float64) bool {
	if r == 0 {
		return true
	}
	cx := math.Max(r, math.Min(size-r, x))
	cy := math.Max(r, math.Min(size-r, y))
	return math.Hypot(x-cx, y-cy) <= r
}

func write(path string, data []byte) {
	if err := os.WriteFile(path, data, 0o644); err != nil {
		panic(err)
	}
}

func writePNG(path string, img image.Image) {
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
}

func main() {
	apps := map[string]palette{
		"apps/play/static":   {bg: ink, path: paper, player: orng, goal: gold},
		"apps/studio/static": {bg: paper, path: ink, player: orng, goal: gold},
	}
	for dir, p := range apps {
		write(dir+"/icon.svg", []byte(svg(p, false)))
		writePNG(dir+"/icon-192.png", raster(p, 192, false))
		writePNG(dir+"/icon-512.png", raster(p, 512, false))
		writePNG(dir+"/icon-512-maskable.png", raster(p, 512, true))
	}
}
