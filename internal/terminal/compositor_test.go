package terminal

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"io"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/mirstar13/go-3d-graphics/internal/engine"
)

func TestColoredReticleCompositesOverScene(t *testing.T) {
	r := NewTerminalRenderer(bufio.NewWriter(io.Discard), 3, 5)
	wall := engine.Color{R: 12, G: 34, B: 56}
	for y, row := range r.Surface {
		for x := range row {
			row[x] = 'x'
			r.ColorBuffer[y][x] = wall
		}
	}
	for _, mode := range []string{"truecolor", "256", "16"} {
		rows := r.ColoredSceneRows(2, 1, mode, "quadrant", SceneOverlays{})
		for y, want := range []string{"▖", "▝+▘", "▘"} {
			// Extract only the overlay cells from the visual row.
			visual := []rune(ansi.Strip(rows[y]))
			got := string(visual[2])
			if y == 1 {
				got = string(visual[1:4])
			}
			if len(visual) != 5 || got != want {
				t.Fatalf("%s row %d = %q", mode, y, string(visual))
			}
		}
		if !strings.Contains(rows[1], background(wall, mode)+"+\x1b[49m") {
			t.Fatalf("%s center should preserve wall color and reset the background", mode)
		}
		if r.Surface[1][2] != 'x' || r.ColorBuffer[1][2] != wall {
			t.Fatalf("%s overlay changed the scene buffers", mode)
		}
		if got := ansi.Strip(r.ColoredSceneRows(0, 0, mode, "quadrant", SceneOverlays{})[0]); !strings.HasPrefix(got, "+▘") {
			t.Fatalf("%s corner reticle = %q", mode, got)
		}
	}
}

func TestSubcellTextureOutputs(t *testing.T) {
	for _, test := range []struct {
		output SubcellOutput
		glyph  rune
	}{
		{"half-block", '▀'},
		{"quadrant", '▘'},
		{"sextant", '\U0001FB00'},
		{"braille", '⠁'},
	} {
		layout := test.output.layout()
		src := image.NewNRGBA(image.Rect(2, 3, 2+layout.width, 3+layout.height))
		src.SetNRGBA(2, 3, color.NRGBA{R: 255, A: 128})
		view, err := TexturePreview(src, 1, 1, test.output, "truecolor")
		if err != nil {
			t.Fatal(err)
		}
		if got := ansi.Strip(view); got != string(test.glyph)+"\n" {
			t.Errorf("%s encoded as %q, want %c", test.output, got, test.glyph)
		}
		if ansi.StringWidth(strings.TrimSuffix(view, "\n")) != 1 || !strings.Contains(view, "\x1b[38;2;128;0;0m") {
			t.Errorf("%s failed cell width or alpha compositing: %q", test.output, view)
		}
	}
}

func TestPixelTextureProtocols(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	src.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 128})
	src.SetNRGBA(1, 0, color.NRGBA{B: 255, A: 255})
	var out bytes.Buffer
	if err := PixelTexturePreview(&out, src, 2, 1, "kitty"); err != nil {
		t.Fatal(err)
	}
	const prefix = "\x1b_Ga=T,f=100,q=2,m=0;"
	const suffix = "\x1b\\"
	if !strings.HasPrefix(out.String(), prefix) || !strings.HasSuffix(out.String(), suffix) {
		t.Fatalf("invalid Kitty frame %q", out.String())
	}
	payload := strings.TrimSuffix(strings.TrimPrefix(out.String(), prefix), suffix)
	img, err := png.Decode(base64.NewDecoder(base64.StdEncoding, strings.NewReader(payload)))
	if err != nil || img.Bounds() != src.Bounds() || img.At(0, 0) != src.At(0, 0) {
		t.Fatalf("Kitty PNG failed to round-trip: %v", err)
	}
	out.Reset()
	if err = PixelTexturePreview(&out, src, 2, 1, "sixel"); err != nil {
		t.Fatal(err)
	}
	if want := "\x1bP0;0;0q\"1;1;2;1#3;2;0;0;100#32;2;66;0;0#3?@$#32@\x1b\\"; out.String() != want {
		t.Fatalf("Sixel frame = %q, want %q", out.String(), want)
	}
}

func TestTexturePatchCachesOpaqueCellsAndBlendsTranslucentCells(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 6, 2))
	for y := range 2 {
		for x := range 2 {
			src.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
			src.SetNRGBA(x+2, y, color.NRGBA{R: 255, A: 128})
		}
	}
	patch, err := NewTexturePatch(src, 3, 1, "quadrant")
	if err != nil {
		t.Fatal(err)
	}
	clear(src.Pix)
	r := NewTerminalRenderer(bufio.NewWriter(io.Discard), 1, 4)
	for _, scene := range []engine.Color{{B: 255}, {G: 255}} {
		for x := range r.Surface[0] {
			r.Surface[0][x], r.ColorBuffer[0][x] = 'x', scene
		}
		row := r.ColoredSceneRows(-1, -1, "truecolor", "quadrant", SceneOverlays{Texture: patch})[0]
		mixed := engine.Color{R: 128, G: scene.G / 2, B: scene.B / 2}
		for _, want := range []string{background(engine.Color{R: 255}, "truecolor"), background(mixed, "truecolor")} {
			if !strings.Contains(row, want+" \x1b[49m") {
				t.Fatalf("patch lost cached samples or current background: %q", row)
			}
		}
		if got := ansi.Strip(row); got != "  ██" {
			t.Fatalf("transparent cell should show the scene: %q", got)
		}
	}
}

func TestSubcellSilhouettePreservesStraightEdges(t *testing.T) {
	r := NewTerminalRenderer(bufio.NewWriter(io.Discard), 3, 3)
	r.BeginFrame()
	for y := range 3 {
		for x := range 3 {
			r.Surface[y][x] = 'x'
			r.ZBuffer[y][x] = 2
			r.ColorBuffer[y][x] = engine.Color{B: 255}
		}
	}
	near := engine.Color{R: 255}
	for _, p := range []image.Point{{1, 1}, {0, 1}, {1, 2}} {
		r.ZBuffer[p.Y][p.X], r.ColorBuffer[p.Y][p.X] = 1, near
	}
	options := SceneOverlays{Silhouettes: true}
	rows := r.ColoredSceneRows(-1, -1, "truecolor", "quadrant", options)
	if !strings.Contains(rows[1], background(near, "truecolor")+"▝") || r.Surface[1][1] != 'x' || r.ZBuffer[1][1] != 1 {
		t.Fatalf("depth corner should display both colors without changing raster buffers: %q", rows[1])
	}
	r.ZBuffer[0][1], r.ColorBuffer[0][1] = 1, near
	rows = r.ColoredSceneRows(-1, -1, "truecolor", "quadrant", options)
	if got := ansi.Strip(rows[1]); got != "███" {
		t.Fatalf("straight edge should retain the full center cell: %q", got)
	}
}
