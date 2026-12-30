package output

import (
	"image/color"
	"math"

	"github.com/charmbracelet/colorprofile"
)

// Contrast is how well text of color a can be read on color b, or the other
// way round, as the WCAG defines it: from 1, the same color, to 21, black on
// white. Below 3 text is hard to read; 4.5 is the usual minimum.
func Contrast(a, b color.Color) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func luminance(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	linear := func(v uint32) float64 {
		x := float64(v) / 0xffff
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
}

// Dark reports whether light text reads better than dark text on bg.
func Dark(bg color.Color) bool {
	return Contrast(color.White, bg) >= Contrast(color.Black, bg)
}

// Readable returns c with as much white or black added as it takes to read it
// on bg with the contrast want, or white or black when no less will do. The
// color is one that a terminal with the profile p can draw: with 256 colors
// the nearest of them, which can be a good deal paler or darker. A grey is
// taken for a color only when nothing else can be read.
func Readable(c, bg color.Color, want float64, p colorprofile.Profile) color.Color {
	end := color.Color(color.Black)
	if Dark(bg) {
		end = color.White
	}
	const steps = 50
	var grey color.Color
	for i := range steps + 1 {
		m := p.Convert(mix(c, end, float64(i)/steps))
		switch {
		case Contrast(m, bg) < want:
		case greyish(c) || !greyish(m):
			return m
		case grey == nil:
			grey = m
		}
	}
	if grey != nil {
		return grey
	}
	return end
}

// greyish reports whether c is a grey, or as good as one.
func greyish(c color.Color) bool {
	r, g, b, _ := c.RGBA()
	return (max(r, g, b)-min(r, g, b))>>8 < 32
}

// mix is a with the share t of b.
func mix(a, b color.Color, t float64) color.Color {
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	part := func(x, y uint32) uint8 { return uint8(math.Round((float64(x)*(1-t) + float64(y)*t) / 0x101)) }
	return color.RGBA{part(ar, br), part(ag, bg), part(ab, bb), 255}
}
