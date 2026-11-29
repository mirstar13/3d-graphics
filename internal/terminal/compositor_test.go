package terminal

import (
	"bufio"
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
		rows := r.ColoredSceneRows(2, 1, mode)
		for y, want := range []string{"▄", "▐+▌", "▀"} {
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
		if got := ansi.Strip(r.ColoredSceneRows(0, 0, mode)[0]); !strings.HasPrefix(got, "+▌") {
			t.Fatalf("%s corner reticle = %q", mode, got)
		}
	}
}
