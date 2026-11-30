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

func blendMask(samples *[8]engine.Color, ink engine.Color, mask image.Rectangle, layout subcellLayout) {
	w, h := strokeGrid/layout.width, strokeGrid/layout.height
	for y := range layout.height {
		for x := range layout.width {
			overlap := mask.Intersect(image.Rect(x*w, y*h, (x+1)*w, (y+1)*h))
			alpha := overlap.Dx() * overlap.Dy() * 255 / (w * h)
			i := y*layout.width + x
			samples[i] = blendSubcell(color.NRGBA{R: ink.R, G: ink.G, B: ink.B, A: uint8(alpha)}, samples[i])
		}
	}
}

type SceneOverlays struct {
	Texture        *TexturePatch
	Silhouettes    bool
	preserveGlyphs bool
}

func composeCell(base engine.Color, corner int, edge engine.Color, texture *textureCell, reticle *overlayCell, layout subcellLayout) subcellColor {
	if texture != nil && texture.opaque && reticle == nil {
		return texture.fitted
	}
	var samples [8]engine.Color
	n := layout.width * layout.height
	for i := range n {
		samples[i] = base
	}
	if corner >= 0 {
		const side = strokeGrid / 2
		x, y := corner%2*side, corner/2*side
		blendMask(&samples, edge, image.Rect(x, y, x+side, y+side), layout)
	}
	if texture != nil {
		for i := range n {
			samples[i] = blendSubcell(texture.samples[i], samples[i])
		}
	}
	if reticle != nil {
		var sum rgbSum
		for _, c := range samples[:n] {
			sum.add(c)
		}
		bg := sum.mean()
		ink := engine.ColorWhite
		if fixedLuminance(bg) >= 160000 {
			ink = engine.ColorBlack
		}
		if reticle.stroke.Empty() {
			return subcellColor{'+', ink, bg}
		}
		blendMask(&samples, ink, reticle.stroke, layout)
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

type compositedCell struct {
	column int
	color  subcellColor
}

func (r *TerminalRenderer) compositeRow(dst []compositedCell, y int, layout subcellLayout, markers []overlayCell, patch *TexturePatch, silhouettes bool) []compositedCell {
	left, right := r.Width, 0
	if len(markers) != 0 {
		left, right = markers[0].x, markers[len(markers)-1].x+1
	}
	patchLeft := 0
	if patch != nil && y < patch.height {
		patchLeft = max(0, r.Width-patch.width-1)
		left, right = min(left, patchLeft), max(right, min(r.Width, patchLeft+patch.width))
	} else {
		patch = nil
	}
	edgeRow := silhouettes && y > 0 && y < r.Height-1
	if edgeRow {
		left, right = min(left, 1), max(right, r.Width-1)
	}
	var top, depth, bottom []float64
	if edgeRow {
		top, depth, bottom = r.ZBuffer[y-1], r.ZBuffer[y], r.ZBuffer[y+1]
	}
	for x := left; x < right; x++ {
		texture := patch.textureCellAt(x, y, patchLeft)
		corner := -1
		var edge engine.Color
		if edgeRow && x > 0 && x < r.Width-1 && (texture == nil || !texture.opaque) {
			z := depth[x]
			cutTop, cutBottom := depthBreak(z, top[x]), depthBreak(z, bottom[x])
			if cutTop && !cutBottom {
				corner, edge = r.silhouetteCorner(x, y, z, top[x], false)
			}
			if cutBottom && !cutTop {
				corner, edge = r.silhouetteCorner(x, y, z, bottom[x], true)
			}
		}
		var marker *overlayCell
		if len(markers) != 0 && markers[0].x == x {
			marker = &markers[0]
			markers = markers[1:]
		}
		if marker != nil || corner >= 0 || texture != nil {
			base := r.ColorBuffer[y][x]
			if r.Surface[y][x] == ' ' {
				base = engine.ColorBlack
			}
			if edge == base {
				corner = -1
			}
			if marker != nil || corner >= 0 || texture != nil {
				dst = append(dst, compositedCell{x, composeCell(base, corner, edge, texture, marker, layout)})
			}
		}
	}
	return dst
}

// ColoredSceneRows encodes the scene with a sparse reticle overlay. Negative
// coordinates omit the reticle. The scene buffers remain available to filters.
func (r *TerminalRenderer) ColoredSceneRows(x, y int, mode string, output SubcellOutput, options SceneOverlays) []string {
	rows := make([]string, 0, r.Height)
	codes := map[engine.Color]string{}
	overlay := reticle(x, y, r.Width, r.Height, output)
	layout := output.layout()
	patch := options.Texture
	if patch != nil && (patch.output != output || output == "text") {
		patch = nil
	}
	silhouettes := options.Silhouettes && output != "text"
	var out strings.Builder
	out.Grow(r.Width * r.Height * 3)
	var scratch []compositedCell
	for row, glyphs := range r.Surface {
		start := out.Len()
		var last engine.Color
		previous := ""
		count := 0
		for count < len(overlay) && overlay[count].y == row {
			count++
		}
		scratch = r.compositeRow(scratch[:0], row, layout, overlay[:count], patch, silhouettes)
		overlay = overlay[count:]
		cells := scratch
		nextOverlay := -1
		if len(cells) != 0 {
			nextOverlay = cells[0].column
		}
		colors := r.ColorBuffer[row]
		for col, glyph := range glyphs {
			if col == nextOverlay {
				cell := cells[0].color
				previous = cell.write(&out, mode)
				out.WriteString("\x1b[49m")
				last = cell.foreground
				cells = cells[1:]
				nextOverlay = -1
				if len(cells) != 0 {
					nextOverlay = cells[0].column
				}
				continue
			}
			color := colors[col]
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
				if !options.preserveGlyphs {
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
