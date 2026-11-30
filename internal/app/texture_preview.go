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
	w, h := terminal.FitTexture(src, 16, 8)
	return terminal.NewTexturePatch(src, w, h, output)
}

func previewTexture(path, protocol string, settings config.Settings, out *os.File) error {
	src, err := loadTextureImage(path)
	if err != nil {
		return err
	}
	return outputTexture(src, protocol, settings, out, 0, 0)
}

func outputTexture(src image.Image, protocol string, settings config.Settings, out *os.File, columns, rows int) error {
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
	if columns == 0 || rows == 0 {
		columns, rows = texturePreviewGrid(settings, out)
		columns, rows = terminal.FitTexture(src, columns, rows)
	}
	view, err := terminal.TexturePreview(src, columns, rows, terminal.SubcellOutput(settings.OverlayOutput), mode)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, view)
	return err
}

func texturePreviewGrid(settings config.Settings, out *os.File) (columns, rows int) {
	columns, rows = 80, 24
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
	return min(columns, 256), min(rows, 128)
}
