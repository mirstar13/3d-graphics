package terminal

import (
	"image"
	"image/color"
	"strings"

	"github.com/mirstar13/go-3d-graphics/internal/engine"
)

// Glyph masks use row-major bits starting at the upper-left sample.
var quadrantGlyphs = [16]rune{' ', '▘', '▝', '▀', '▖', '▌', '▞', '▛', '▗', '▚', '▐', '▜', '▄', '▙', '▟', '█'}

type overlayCell struct {
	x, y   int
	stroke image.Rectangle
}

const strokeGrid = 12 // Divisible by every supported subcell grid dimension.

func (c overlayCell) composite(scene, ink engine.Color, layout subcellLayout) subcellColor {
	if c.stroke.Empty() {
		return subcellColor{'+', ink, scene}
	}
	var samples [8]engine.Color
	w, h := strokeGrid/layout.width, strokeGrid/layout.height
	for y := range layout.height {
		for x := range layout.width {
			overlap := c.stroke.Intersect(image.Rect(x*w, y*h, (x+1)*w, (y+1)*h))
			alpha := overlap.Dx() * overlap.Dy() * 255 / (w * h)
			samples[y*layout.width+x] = blendSubcell(color.NRGBA{R: ink.R, G: ink.G, B: ink.B, A: uint8(alpha)}, scene)
		}
	}
	return layout.fit(samples)
}

// The center remains a conventional plus at the aim cell. Narrow arm strokes
// are sampled only in the adjacent cells, in row order for the ANSI encoder.
func reticle(x, y, width, height int, output SubcellOutput) []overlayCell {
	if x < 0 || x >= width || y < 0 || y >= height {
		return nil
	}
	center := overlayCell{x: x, y: y}
	if output == "text" {
		return []overlayCell{center}
	}
	cells := make([]overlayCell, 0, 5)
	if y > 0 {
		cells = append(cells, overlayCell{x, y - 1, image.Rect(4, 8, 6, 12)})
	}
	if x > 0 {
		cells = append(cells, overlayCell{x - 1, y, image.Rect(8, 4, 12, 6)})
	}
	cells = append(cells, center)
	if x+1 < width {
		cells = append(cells, overlayCell{x + 1, y, image.Rect(0, 4, 4, 6)})
	}
	if y+1 < height {
		cells = append(cells, overlayCell{x, y + 1, image.Rect(4, 0, 6, 4)})
	}
	return cells
}

// ColoredSceneRows encodes the scene with a sparse reticle overlay. Negative
// coordinates omit the reticle. The scene buffers remain available to filters.
func (r *TerminalRenderer) ColoredSceneRows(x, y int, mode string, output SubcellOutput) []string {
	rows := make([]string, 0, r.Height)
	codes := map[engine.Color]string{}
	overlay := reticle(x, y, r.Width, r.Height, output)
	layout := output.layout()
	var out strings.Builder
	out.Grow(r.Width * r.Height * 3)
	for row, glyphs := range r.Surface {
		start := out.Len()
		var last engine.Color
		previous := ""
		nextOverlay := -1
		if len(overlay) > 0 && overlay[0].y == row {
			nextOverlay = overlay[0].x
		}
		for col, glyph := range glyphs {
			color := r.ColorBuffer[row][col]
			if col == nextOverlay {
				ink := engine.ColorWhite
				if glyph == ' ' {
					color = engine.ColorBlack
				} else if 299*int(color.R)+587*int(color.G)+114*int(color.B) >= 160000 {
					ink = engine.ColorBlack
				}
				cell := overlay[0].composite(color, ink, layout)
				previous = cell.write(&out, mode)
				out.WriteString("\x1b[49m")
				last = cell.foreground
				overlay = overlay[1:]
				nextOverlay = -1
				if len(overlay) > 0 && overlay[0].y == row {
					nextOverlay = overlay[0].x
				}
				continue
			}
			if glyph != ' ' {
				if previous == "" || last != color {
					last = color
					code, ok := codes[color]
					if !ok {
						code = Foreground(color, mode)
						if code == "\x1b[30m" {
							code = "\x1b[90m"
						}
						codes[color] = code
					}
					if code != previous {
						out.WriteString(code)
						previous = code
					}
				}
				glyph = engine.FILLED_CHAR
			}
			out.WriteRune(glyph)
		}
		if previous != "" {
			out.WriteString("\x1b[0m")
		}
		rows = append(rows, out.String()[start:])
	}
	return rows
}
