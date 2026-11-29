package app

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"

	"github.com/mirstar13/go-3d-graphics/internal/game"
	"github.com/mirstar13/go-3d-graphics/internal/terminal"
)

const hudSegments = 8

func hudProgress(o game.ObjectiveStatus) int {
	if o.Outcome == game.Lost {
		return 0
	}
	if o.TickLimit == 0 {
		return hudSegments
	}
	fraction := 1 - float64(min(o.Tick, o.TickLimit))/float64(o.TickLimit)
	return int(math.Ceil(fraction * hudSegments))
}

func proceduralHUD(cache *terminal.HUDTextureCache, output terminal.SubcellOutput, objective game.ObjectiveStatus) *terminal.TexturePatch {
	segments := hudProgress(objective)
	return cache.Resolve(uint64(segments), output, func() image.Image {
		return drawHUD(segments)
	})
}

// drawHUD produces a transparent instrument panel with an eight-segment timer.
func drawHUD(segments int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 24))
	fill := func(rect image.Rectangle, c color.NRGBA) {
		draw.Draw(img, rect, image.NewUniform(c), image.Point{}, draw.Src)
	}
	border := color.NRGBA{R: 72, G: 172, B: 195, A: 225}
	panel := color.NRGBA{R: 9, G: 23, B: 37, A: 210}
	fill(image.Rect(4, 4, 60, 20), border)
	fill(image.Rect(6, 6, 58, 18), panel)
	ink := color.NRGBA{R: 78, G: 234, B: 183, A: 255}
	if segments <= 2 {
		ink = color.NRGBA{R: 255, G: 168, B: 74, A: 255}
	}
	for i := range hudSegments {
		c := color.NRGBA{R: 27, G: 52, B: 67, A: 235}
		if i < segments {
			c = ink
		}
		x := 8 + 6*i
		fill(image.Rect(x, 8, x+4, 16), c)
	}
	return img
}

func writeHUDPNG(path string) error {
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	if err := png.Encode(out, drawHUD(hudSegments)); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
