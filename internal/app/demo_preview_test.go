package app

import (
	"image/color"
	"testing"

	"github.com/mirstar13/go-3d-graphics/internal/config"
	"github.com/mirstar13/go-3d-graphics/internal/demo"
)

func TestEveryDemoRendersATexture(t *testing.T) {
	for index, name := range demo.Names {
		t.Run(name, func(t *testing.T) {
			const width, height = 80, 48
			img, err := renderDemoTexture(index, width, height, config.Default())
			if err != nil {
				t.Fatal(err)
			}
			if b := img.Bounds(); b.Dx() != width || b.Dy() != height {
				t.Fatalf("unexpected texture bounds %v", b)
			}
			black := color.RGBA{A: 255}
			for y := range height {
				for x := range width {
					if img.At(x, y) != black {
						return
					}
				}
			}
			t.Fatal("preview rendered an empty scene")
		})
	}
}
