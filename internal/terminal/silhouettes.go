package terminal

import (
	"math"

	"github.com/mirstar13/go-3d-graphics/internal/engine"
)

// silhouetteCorner reconstructs one corner of a cell from its resolved depth
// and colors. Two perpendicular neighbors must agree on the other surface.
// Opposing neighbors must support the center surface, preserving straight
// edges and narrow features. This estimates coverage in screen space.
func (r *TerminalRenderer) silhouetteCorner(x, y int, z, otherZ float64, cutBottom bool) (quadrant int, other engine.Color) {
	left, right := r.ZBuffer[y][x-1], r.ZBuffer[y][x+1]
	cutLeft, cutRight := depthBreak(z, left), depthBreak(z, right)
	if cutLeft == cutRight {
		return -1, engine.Color{}
	}
	dx, dy := -1, -1
	if cutRight {
		dx, quadrant = 1, 1
		left = right
	}
	if cutBottom {
		dy, quadrant = 1, quadrant+2
	}
	if depthBreak(left, otherZ) {
		return -1, engine.Color{}
	}
	a, b := engine.ColorBlack, engine.ColorBlack
	if !math.IsInf(left, 1) {
		a, b = r.ColorBuffer[y][x+dx], r.ColorBuffer[y+dy][x]
	}
	other = engine.Color{R: midpoint(a.R, b.R), G: midpoint(a.G, b.G), B: midpoint(a.B, b.B)}
	return quadrant, other
}

func midpoint(a, b uint8) uint8 { return uint8((int(a) + int(b) + 1) / 2) }

// Cleared cells use positive infinity, which compares equal to itself.
func depthBreak(a, b float64) bool {
	const ratio = 1.02
	return a > ratio*b || b > ratio*a
}
