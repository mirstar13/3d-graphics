package app

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mirstar13/go-3d-graphics/internal/terminal"
	"golang.org/x/term"
)

type projectView struct {
	text          string
	width, height int
	freeLook      bool
}

func runLatestFramePlayer(m *projectPlayer) error {
	fd := int(os.Stdin.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return err
	}
	defer term.Restore(fd, state)
	writer := bufio.NewWriter(os.Stdout)
	console := terminal.NewTerminalRenderer(writer, 1, 1)
	if err := console.Initialize(); err != nil {
		return err
	}
	defer console.Shutdown()
	// Bubble Tea keeps ownership of input, including Windows mouse handling.
	// The presentation worker owns ANSI output and differences between views.
	fmt.Fprint(writer, "\033[?1004h\033[?1006h\033[?1002h\033[?2004h")
	defer func() {
		fmt.Fprint(writer, "\033[?1003l\033[?1002l\033[?1006l\033[?1004l\033[?2004l")
		writer.Flush()
	}()
	output := projectViewWriter{writer: writer}
	var writeErr error
	presenter := terminal.NewLatestFrame(func(view projectView) {
		if writeErr == nil {
			writeErr = output.write(view)
		}
	})
	m.behind = presenter.Behind
	m.present = presenter.Submit
	m.checkTerminalSize()
	m.submitView()
	_, err = tea.NewProgram(m, tea.WithoutRenderer(), tea.WithInput(os.Stdin), tea.WithReportFocus(), tea.WithMouseCellMotion()).Run()
	presenter.Close()
	return errors.Join(err, writeErr)
}

type projectViewWriter struct {
	writer   *bufio.Writer
	previous projectView
	rows     []string
}

func (p *projectViewWriter) write(view projectView) error {
	writer := p.writer

	if view.width != p.previous.width || view.height != p.previous.height {
		fmt.Fprint(writer, "\033[2J")
		p.rows = nil
	}
	if view.freeLook != p.previous.freeLook {
		if view.freeLook {
			fmt.Fprint(writer, "\033[?1002l\033[?1003h")
		} else {
			fmt.Fprint(writer, "\033[?1003l\033[?1002h")
		}
	}
	current := strings.Split(view.text, "\n")
	for y, row := range current {
		if y >= len(p.rows) || row != p.rows[y] {
			fmt.Fprintf(writer, "\033[%d;1H%s\033[K", y+1, row)
		}
	}
	if len(current) < len(p.rows) {
		fmt.Fprintf(writer, "\033[%d;1H\033[J", len(current)+1)
	}
	if err := writer.Flush(); err != nil {
		return err
	}
	p.previous, p.rows = view, current
	return nil
}

func (m *projectPlayer) submitView() {
	if m.present == nil {
		return
	}
	view := projectView{m.View(), m.width, m.height, m.mouseLook && !m.project.Manifest.MouseLook.DragOnly}
	if view != m.previousView {
		m.present(view)
		m.previousView = view
	}
}

type playerResizePoll struct{}

func pollPlayerTerminal() tea.Cmd {
	return tea.Tick(200*time.Millisecond, func(time.Time) tea.Msg { return playerResizePoll{} })
}

func (m *projectPlayer) checkTerminalSize() {
	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err == nil && width > 1 && height > 1 && (width != m.width || height != m.height) {
		m.update(tea.WindowSizeMsg{Width: width, Height: height}, time.Now)
	}
}
