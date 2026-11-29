package terminal

import (
	"fmt"
	"image"
	"image/color"

	"github.com/mirstar13/go-3d-graphics/internal/engine"
)

// TexturePatch is a bounded, immutable cache for a screen-space texture. Opaque
// cells cache their fitted glyph and colors. Translucent cells retain RGBA
// samples so they can be composited against the current frame.
type TexturePatch struct {
	width, height int
	output        SubcellOutput
	cells         []textureCell
}

type textureCell struct {
	samples [8]color.NRGBA
	fitted  subcellColor
	visible bool
	opaque  bool
}

func NewTexturePatch(src image.Image, columns, rows int, output SubcellOutput) (*TexturePatch, error) {
	if columns < 1 || columns > 256 || rows < 1 || rows > 128 || src.Bounds().Empty() {
		return nil, fmt.Errorf("texture patch requires a nonempty image and a grid of 1–256 columns by 1–128 rows")
	}
	p := &TexturePatch{width: columns, height: rows, output: output, cells: make([]textureCell, columns*rows)}
	layout := output.layout()
	for y := range rows {
		for x := range columns {
			cell := &p.cells[y*columns+x]
			cell.opaque = true
			var colors [8]engine.Color
			cell.samples = sampleTextureCell(src, x, y, columns, rows, layout)
			for k, sample := range cell.samples[:layout.width*layout.height] {
				cell.visible = cell.visible || sample.A != 0
				cell.opaque = cell.opaque && sample.A == 255
				colors[k] = engine.Color{R: sample.R, G: sample.G, B: sample.B}
			}
			if cell.opaque {
				cell.fitted = layout.fit(colors)
			}
		}
	}
	return p, nil
}

// textureCellAt positions the HUD patch in the upper-right of the viewport.
// The caller clips to the viewport by passing only visible cells.
func (p *TexturePatch) textureCellAt(x, y, left int) *textureCell {
	if p == nil || y >= p.height || x < left || x-left >= p.width {
		return nil
	}
	cell := &p.cells[y*p.width+x-left]
	if !cell.visible {
		return nil
	}
	return cell
}
