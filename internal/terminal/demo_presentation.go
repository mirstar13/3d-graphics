package terminal

import (
	"fmt"
	"io"
)

type demoFrame struct {
	width, height, x, y int
	rows                []string
	status              string
}

func (f demoFrame) write(w io.Writer, previous demoFrame) {
	if f.width != previous.width || f.height != previous.height || f.x != previous.x || f.y != previous.y {
		fmt.Fprint(w, "\033[2J")
		previous = demoFrame{}
	}
	for y, row := range f.rows {
		if y >= len(previous.rows) || row != previous.rows[y] {
			fmt.Fprintf(w, "\033[%d;%dH%s\033[K", f.y+y+1, f.x+1, row)
		}
	}
	if f.status != previous.status {
		fmt.Fprintf(w, "\033[%d;%dH\033[K%s", f.y+f.height+1, f.x+1, f.status)
	}
}

func (r *TerminalRenderer) StartLatestPresentation() *LatestFrame[demoFrame] {
	r.latestPresentation = true
	writer := r.Writer
	var previous demoFrame
	return NewLatestFrame(func(frame demoFrame) {
		frame.write(writer, previous)
		if writer.Flush() == nil {
			previous = frame
		} else {
			previous = demoFrame{}
		}
	})
}

func (r *TerminalRenderer) QueuePresentation(p *LatestFrame[demoFrame], output SubcellOutput, overlays SceneOverlays) {
	p.Submit(r.encodeDemoFrame(output, overlays))
}

// PresentDemoOverlay presents the composed demo through the synchronous writer.
func (r *TerminalRenderer) PresentDemoOverlay(output SubcellOutput, overlays SceneOverlays) {
	frame := r.encodeDemoFrame(output, overlays)
	r.presentBuffer.Reset()
	frame.write(&r.presentBuffer, r.previousDemoFrame)
	if r.flushFrame() {
		r.previousDemoFrame = frame
	} else {
		r.previousDemoFrame = demoFrame{}
	}
}

func (r *TerminalRenderer) encodeDemoFrame(output SubcellOutput, overlays SceneOverlays) demoFrame {
	status := r.statusLine()
	if len(status) > r.Width {
		status = status[:r.Width]
	}
	color := "none"
	if r.UseColor {
		color = r.ColorMode
		if color == "" {
			color = "truecolor"
		}
	}
	var rows []string
	if r.UseColor && output != "text" && (overlays.Texture != nil || overlays.Silhouettes) {
		overlays.preserveGlyphs = true
		rows = r.ColoredSceneRows(-1, -1, color, output, overlays)
	} else {
		rows = make([]string, r.Height)
		for y := range rows {
			rows[y] = EncodeRow(r.Surface[y], r.ColorBuffer[y], color, -1)
		}
	}
	return demoFrame{r.Width, r.Height, r.OffsetX, r.OffsetY, rows, status}
}
