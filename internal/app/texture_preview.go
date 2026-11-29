package app

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"

	"github.com/mirstar13/go-3d-graphics/internal/config"
	"github.com/mirstar13/go-3d-graphics/internal/terminal"
	"golang.org/x/term"
)

func loadTextureImage(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	meta, _, err := image.DecodeConfig(file)
	if err != nil {
		return nil, err
	}
	const maxPixels = 16 * 1024 * 1024
	if meta.Width < 1 || meta.Height < 1 || meta.Width > maxPixels/meta.Height {
		return nil, fmt.Errorf("texture preview accepts images up to %d pixels", maxPixels)
	}
	if _, err = file.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	src, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}
	return src, nil
}

func loadHUDTexture(path string, output terminal.SubcellOutput) (*terminal.TexturePatch, error) {
	if path == "" {
		return nil, nil
	}
	src, err := loadTextureImage(path)
	if err != nil {
		return nil, fmt.Errorf("load HUD texture %q: %w", path, err)
	}
	w, h := textureFit(src, 16, 8)
	return terminal.NewTexturePatch(src, w, h, output)
}

func previewTexture(path, protocol string, settings config.Settings, out *os.File) error {
	src, err := loadTextureImage(path)
	if err != nil {
		return err
	}
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	if protocol != "" {
		const maxSide = 768
		scale := min(1, float64(maxSide)/float64(max(w, h)))
		return terminal.PixelTexturePreview(out, src, max(1, int(float64(w)*scale)), max(1, int(float64(h)*scale)), protocol)
	}
	mode, err := terminal.ResolveColorMode(settings.Color)
	if err != nil {
		return err
	}
	columns, rows := 80, 24
	if w, h, err := term.GetSize(int(out.Fd())); err == nil {
		columns, rows = max(1, w-1), max(1, h-1)
	}
	if !settings.Fullscreen {
		if settings.Width > 0 {
			columns = min(columns, settings.Width)
		}
		if settings.Height > 0 {
			rows = min(rows, settings.Height)
		}
	}
	columns, rows = min(columns, 256), min(rows, 128)
	columns, rows = textureFit(src, columns, rows)
	view, err := terminal.TexturePreview(src, columns, rows, terminal.SubcellOutput(settings.OverlayOutput), mode)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, view)
	return err
}

func textureFit(src image.Image, columns, rows int) (int, int) {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	// Approximate the aspect ratio of a typical terminal cell as 1:2.
	aspect := 2 * float64(w) / float64(h)
	if float64(columns)/float64(rows) > aspect {
		columns = max(1, int(float64(rows)*aspect+.5))
	} else {
		rows = max(1, int(float64(columns)/aspect+.5))
	}
	return columns, rows
}
