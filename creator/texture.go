package creator

import (
	"fmt"
	"image"
	"slices"

	"github.com/mirstar13/go-3d-graphics/internal/terminal"
)

// TexturePreview encodes an in-memory image into a terminal cell grid. Output
// can be text, half-block, quadrant, sextant, or braille. Empty output selects
// quadrant. Color accepts auto, none, 16, 256, or truecolor.
func TexturePreview(src image.Image, columns, rows int, output, color string) (string, error) {
	if src == nil {
		return "", fmt.Errorf("texture preview requires an image")
	}
	if output != "" && !slices.Contains(terminal.SubcellOutputs, output) {
		return "", fmt.Errorf("unknown texture output %q", output)
	}
	mode, err := terminal.ResolveColorMode(color)
	if err != nil {
		return "", err
	}
	return terminal.TexturePreview(src, columns, rows, terminal.SubcellOutput(output), mode)
}
