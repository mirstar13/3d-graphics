package app

import (
	"bufio"
	"fmt"
	"image"
	"image/color"
	"io"
	"os"

	"github.com/mirstar13/go-3d-graphics/internal/config"
	"github.com/mirstar13/go-3d-graphics/internal/demo"
	"github.com/mirstar13/go-3d-graphics/internal/engine"
	"github.com/mirstar13/go-3d-graphics/internal/terminal"
)

func buildDemoScene(index int, orientation engine.OrientationType, cfg engine.EngineConfig) (*engine.Scene, *engine.LightingSystem) {
	scene := engine.NewScene()
	demo.ConfigureCamera(scene.Camera, index, orientation)
	scene.Camera.SetFOV(cfg.FOVX, cfg.FOVY)
	lighting := demo.SetupLighting(scene.Camera, index)
	demo.BuildScene(scene, index)
	return scene, lighting
}

func previewDemo(index int, protocol string, settings config.Settings, out *os.File) error {
	columns, rows := texturePreviewGrid(settings, out)
	mode, err := terminal.ResolveColorMode(settings.Color)
	if err != nil {
		return err
	}
	sampleW, sampleH := terminal.SubcellOutput(settings.OverlayOutput).SampleGrid()
	if mode == "none" {
		sampleW, sampleH = 1, 1
	}
	if protocol != "" {
		// Square pixels approximate the terminal grid's 1:2 cell aspect.
		sampleW, sampleH = 2, 4
	}
	src, err := renderDemoTexture(index, columns*sampleW, rows*sampleH, settings)
	if err != nil {
		return err
	}
	return outputTexture(src, protocol, settings, out, columns, rows)
}

func renderDemoTexture(index, width, height int, settings config.Settings) (image.Image, error) {
	cfg := settings.EngineConfig()
	if !isTerminalBackend(cfg.Backend) {
		return nil, fmt.Errorf("demo texture previews require a terminal renderer")
	}
	scene, lighting := buildDemoScene(index, engine.OrientationTerminal, cfg)
	sim, err := newConfiguredSimulation(scene, lighting, index, settings.Physics)
	if err != nil {
		return nil, err
	}
	sim.prepareRender()

	base := terminal.NewTerminalRenderer(bufio.NewWriter(io.Discard), height, width)
	base.UseOpenGLRaster = cfg.Backend == "terminal-gl-raster"
	base.UseOpenGLFXAA = cfg.Backend == "terminal-gl" && cfg.AAMode == engine.AAFXAA
	if !demo.PresetAt(index).Shadows {
		base.ShadowRenderer = nil
	}
	base.InitializeOffscreen()
	defer base.Shutdown()
	renderer := terminal.ComposeRenderer(base, cfg)
	renderer.SetCamera(scene.Camera)
	renderer.SetLightingSystem(lighting)
	renderer.RenderScene(scene)
	renderer.EndFrame()

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y, row := range base.ColorBuffer {
		for x, c := range row {
			img.SetRGBA(x, y, color.RGBA{R: c.R, G: c.G, B: c.B, A: 255})
		}
	}
	return img, nil
}
