package creator

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestGeneratedHUDTexture(t *testing.T) {
	g, err := Open("../examples/switch-room", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	calls := 0
	revision := uint64(0)
	draw := func() image.Image {
		calls++
		img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
		img.SetNRGBA(0, 0, color.NRGBA{R: uint8(120 + revision), A: 255})
		return img
	}
	show := true
	m := &terminalGame{game: g, colorMode: "truecolor", columns: 80, rows: 24}
	m.options.HUDTexture = func() HUDFrame {
		if !show {
			return HUDFrame{}
		}
		return HUDFrame{Revision: revision, Draw: draw}
	}
	m.draw()
	m.draw()
	if calls != 1 || !strings.Contains(m.frame, "\x1b[48;2;120;0;0m") {
		t.Fatal("HUD should render and cache its first image")
	}
	revision++
	m.draw()
	if calls != 2 || !strings.Contains(m.frame, "\x1b[48;2;121;0;0m") {
		t.Fatal("HUD should redraw after a revision change")
	}
	show = false
	m.draw()
	if strings.Contains(m.frame, "\x1b[48;2;121;0;0m") {
		t.Fatal("HUD should hide the previous image")
	}
	show = true
	m.draw()
	if calls != 3 {
		t.Fatal("reappearing HUD should regenerate even at the same revision")
	}
	view, err := TexturePreview(draw(), 1, 1, "quadrant", "truecolor")
	if err != nil || !strings.Contains(view, "\x1b[48;2;121;0;0m") {
		t.Fatalf("in-memory texture preview failed: %q, %v", view, err)
	}
}
