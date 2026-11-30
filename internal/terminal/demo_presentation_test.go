package terminal

import (
	"bufio"
	"bytes"
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/mirstar13/go-3d-graphics/internal/engine"
)

func TestDemoOverlaySynchronousAndLatest(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 111, G: 19, B: 205, A: 255})
	patch, err := NewTexturePatch(src, 1, 1, "quadrant")
	if err != nil {
		t.Fatal(err)
	}
	for _, latest := range []bool{false, true} {
		var output bytes.Buffer
		r := NewTerminalRenderer(bufio.NewWriter(&output), 2, 4)
		r.ColorMode, r.UseColor = "truecolor", true
		r.Surface[0][0], r.ColorBuffer[0][0] = '+', engine.ColorWhite
		overlays := SceneOverlays{Texture: patch}
		if latest {
			presenter := r.StartLatestPresentation()
			r.QueuePresentation(presenter, "quadrant", overlays)
			presenter.Close()
		} else {
			r.PresentDemoOverlay("quadrant", overlays)
			r.PresentDemoOverlay("quadrant", overlays)
			if n, _ := r.FrameOutput(); n != 0 {
				t.Fatalf("unchanged frame rewrote %d bytes", n)
			}
		}
		if got := output.String(); !strings.Contains(got, "\x1b[48;2;111;19;205m") || !strings.Contains(got, "+") {
			t.Fatalf("latest=%v lost the patch or scene glyph: %q", latest, got)
		}
	}
}
