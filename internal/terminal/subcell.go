package terminal

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/mirstar13/go-3d-graphics/internal/engine"
)

// SubcellOutput selects how samples within a terminal cell are presented.
type SubcellOutput string

var SubcellOutputs = []string{"text", "half-block", "quadrant", "sextant", "braille"}

// SampleGrid reports the independent color samples used by one output cell.
func (o SubcellOutput) SampleGrid() (columns, rows int) {
	if o == "text" {
		return 1, 1
	}
	layout := o.layout()
	return layout.width, layout.height
}

type subcellLayout struct {
	width, height int
	glyph         func(int) rune
}

func (o SubcellOutput) layout() subcellLayout {
	switch o {
	case "half-block":
		return subcellLayout{1, 2, func(mask int) rune { return [4]rune{' ', '▀', '▄', '█'}[mask] }}
	case "sextant":
		return subcellLayout{2, 3, sextantGlyph}
	case "braille":
		return subcellLayout{2, 4, brailleGlyph}
	default:
		return subcellLayout{2, 2, func(mask int) rune { return quadrantGlyphs[mask] }}
	}
}

func sextantGlyph(mask int) rune {
	switch mask {
	case 0:
		return ' '
	case 21:
		return '▌'
	case 42:
		return '▐'
	case 63:
		return '█'
	}
	index := mask - 1
	if mask > 21 {
		index--
	}
	if mask > 42 {
		index--
	}
	return rune(0x1FB00 + index)
}

func brailleGlyph(mask int) rune {
	var dots rune
	for i, bit := range [8]rune{1, 8, 2, 16, 4, 32, 64, 128} {
		if mask&(1<<i) != 0 {
			dots |= bit
		}
	}
	return 0x2800 + dots
}

type subcellColor struct {
	glyph                  rune
	foreground, background engine.Color
}

type rgbSum struct {
	r, g, b int
	count   int
}

func (s *rgbSum) add(c engine.Color) {
	s.r += int(c.R)
	s.g += int(c.G)
	s.b += int(c.B)
	s.count++
}

func (s rgbSum) mean() engine.Color {
	if s.count == 0 {
		return engine.ColorBlack
	}
	half := s.count / 2
	return engine.Color{R: uint8((s.r + half) / s.count), G: uint8((s.g + half) / s.count), B: uint8((s.b + half) / s.count)}
}

// fit picks the two RGB means and glyph mask with the lowest squared error.
// Complementary masks are equivalent for the block layouts. Braille dots and
// their background are asymmetric, so use fewer dots when both fits tie.
func (l subcellLayout) fit(samples [8]engine.Color) subcellColor {
	n := l.width * l.height
	best := subcellColor{}
	bestError := n*3*255*255 + 1
	bestCount := n + 1
	for mask := 0; mask < 1<<(n-1); mask++ {
		var sums [2]rgbSum
		for i, c := range samples[:n] {
			sums[mask>>i&1].add(c)
		}
		palette := [2]engine.Color{sums[0].mean(), sums[1].mean()}
		var err int
		for i, c := range samples[:n] {
			p := palette[mask>>i&1]
			dr, dg, db := int(c.R)-int(p.R), int(c.G)-int(p.G), int(c.B)-int(p.B)
			err += dr*dr + dg*dg + db*db
		}
		glyphMask := mask
		count := sums[1].count
		if count > sums[0].count {
			count = sums[0].count
			glyphMask ^= (1 << n) - 1
			palette[0], palette[1] = palette[1], palette[0]
		}
		if err < bestError || (err == bestError && count < bestCount) {
			best = subcellColor{l.glyph(glyphMask), palette[1], palette[0]}
			bestError, bestCount = err, count
			if err == 0 {
				break
			}
		}
	}
	return best
}

func blendSubcell(over color.NRGBA, under engine.Color) engine.Color {
	a := int(over.A)
	blend := func(top, bottom uint8) uint8 {
		return uint8((int(top)*a + int(bottom)*(255-a) + 127) / 255)
	}
	return engine.Color{R: blend(over.R, under.R), G: blend(over.G, under.G), B: blend(over.B, under.B)}
}

// TexturePreview displays an image in a bounded cell grid. Alpha is composited
// against black and the image is sampled at the center of each subcell.
func TexturePreview(src image.Image, columns, rows int, output SubcellOutput, mode string) (string, error) {
	bounds := src.Bounds()
	if columns < 1 || columns > 256 || rows < 1 || rows > 128 || bounds.Empty() {
		return "", fmt.Errorf("texture preview requires a nonempty image and a grid of 1–256 columns by 1–128 rows")
	}
	layout := output.layout()
	var out strings.Builder
	for y := range rows {
		for x := range columns {
			if output == "text" || mode == "none" {
				c := textureSample(src, x, y, columns, rows)
				brightness := (int(c.R) + int(c.G) + int(c.B)) / 3
				out.WriteByte(engine.SHADING_RAMP[brightness*(len(engine.SHADING_RAMP)-1)/255])
				continue
			}
			var samples [8]engine.Color
			for i, sample := range sampleTextureCell(src, x, y, columns, rows, layout) {
				samples[i] = blendSubcell(sample, engine.ColorBlack)
			}
			layout.fit(samples).write(&out, mode)
		}
		if output != "text" && mode != "none" {
			out.WriteString("\x1b[0m")
		}
		out.WriteByte('\n')
	}
	return out.String(), nil
}

func sampleTextureCell(src image.Image, x, y, columns, rows int, layout subcellLayout) [8]color.NRGBA {
	var samples [8]color.NRGBA
	for j := range layout.height {
		for i := range layout.width {
			c := imageSample(src, x*layout.width+i, y*layout.height+j, columns*layout.width, rows*layout.height)
			samples[j*layout.width+i] = color.NRGBAModel.Convert(c).(color.NRGBA)
		}
	}
	return samples
}

func textureSample(src image.Image, x, y, width, height int) engine.Color {
	c := color.NRGBAModel.Convert(imageSample(src, x, y, width, height)).(color.NRGBA)
	return blendSubcell(c, engine.ColorBlack)
}

func imageSample(src image.Image, x, y, width, height int) color.Color {
	b := src.Bounds()
	sx := b.Min.X + int(int64(2*x+1)*int64(b.Dx())/int64(2*width))
	sy := b.Min.Y + int(int64(2*y+1)*int64(b.Dy())/int64(2*height))
	return src.At(sx, sy)
}

func (c subcellColor) write(out *strings.Builder, mode string) string {
	foreground := Foreground(c.foreground, mode)
	out.WriteString(foreground)
	out.WriteString(background(c.background, mode))
	out.WriteRune(c.glyph)
	return foreground
}
