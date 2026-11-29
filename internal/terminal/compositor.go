package terminal

import (
	"strings"

	"github.com/mirstar13/go-3d-graphics/internal/engine"
)

// Quadrant order is upper-left, upper-right, lower-left, lower-right.
const (
	upperLeft = 1 << iota
	upperRight
	lowerLeft
	lowerRight
)

var quadrantGlyphs = [16]rune{' ', '▘', '▝', '▀', '▖', '▌', '▞', '▛', '▗', '▚', '▐', '▜', '▄', '▙', '▟', '█'}

type overlayCell struct {
	x, y int
	mask int
}

func (c overlayCell) write(out *strings.Builder, scene, ink engine.Color, mode string) string {
	glyph := '+'
	if c.mask != 0 {
		glyph = quadrantGlyphs[c.mask]
	}
	foreground := Foreground(ink, mode)
	out.WriteString(foreground)
	out.WriteString(background(scene, mode))
	out.WriteRune(glyph)
	out.WriteString("\x1b[49m")
	return foreground
}

// reticle lists the touched cells in row order. The center is a text glyph
// drawn over the scene color. Each arm exposes part of the underlying cell.
func reticle(x, y, width, height int) []overlayCell {
	if x < 0 || x >= width || y < 0 || y >= height {
		return nil
	}
	cells := make([]overlayCell, 0, 5)
	if y > 0 {
		cells = append(cells, overlayCell{x, y - 1, lowerLeft | lowerRight})
	}
	if x > 0 {
		cells = append(cells, overlayCell{x - 1, y, upperRight | lowerRight})
	}
	cells = append(cells, overlayCell{x, y, 0})
	if x+1 < width {
		cells = append(cells, overlayCell{x + 1, y, upperLeft | lowerLeft})
	}
	if y+1 < height {
		cells = append(cells, overlayCell{x, y + 1, upperLeft | upperRight})
	}
	return cells
}

// ColoredSceneRows encodes the scene with a sparse reticle overlay. Negative
// coordinates omit the reticle. The scene buffers remain available to filters.
func (r *TerminalRenderer) ColoredSceneRows(x, y int, mode string) []string {
	rows := make([]string, 0, r.Height)
	codes := map[engine.Color]string{}
	overlay := reticle(x, y, r.Width, r.Height)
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
				previous = overlay[0].write(&out, color, ink, mode)
				last = ink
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
				if glyph != '+' || x < 0 {
					glyph = engine.FILLED_CHAR
				}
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
