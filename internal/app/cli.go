package app

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/pprof"

	"github.com/mirstar13/go-3d-graphics/internal/config"
	"github.com/mirstar13/go-3d-graphics/internal/demo"
	"github.com/mirstar13/go-3d-graphics/internal/terminal"
)

type commandOptions struct {
	projectEditor         bool
	projectPath           string
	playProject, playerID string
	path                  string
	settingsScreen        bool
	cpuProfile            string
	memoryProfile         string
	frameTrace            string
	texturePreview        string
	demoPreview           int
	imageProtocol         string
	hudPNG                string
}

func readCommand(args []string, output io.Writer) (config.Settings, commandOptions, error) {
	settings := config.Default()
	options := commandOptions{}
	flags := flag.NewFlagSet("3d-graphics", flag.ContinueOnError)
	flags.SetOutput(output)
	flags.StringVar(&options.playProject, "play-project", "", "play a saved scene with its objective HUD")
	flags.StringVar(&options.playerID, "player", "", "dynamic entity ID controlled by arrows and Space")
	flags.BoolVar(&options.projectEditor, "editor", false, "open the project editor")
	flags.StringVar(&options.projectPath, "project", "", "open a project directory in the editor")
	flags.StringVar(&options.path, "config", "renderer.yaml", "YAML settings file")
	flags.BoolVar(&options.settingsScreen, "settings", false, "open the settings editor")
	flags.StringVar(&options.cpuProfile, "cpuprofile", "", "write CPU profile to file")
	flags.BoolVar(&settings.Fullscreen, "fill-terminal", false, "render across all usable cells in the current terminal")
	flags.StringVar(&options.frameTrace, "frame-trace", "", "save up to 600 completed demo frames as CSV on leaving the scene (new file)")
	flags.StringVar(&options.memoryProfile, "memprofile", "", "write memory profile to file")
	flags.StringVar(&settings.Renderer, "renderer", settings.Renderer, "registered rendering backend")
	flags.IntVar(&settings.Demo, "demo", settings.Demo, fmt.Sprintf("scene number (1-%d)", len(demo.Presets)))
	flags.StringVar(&settings.RenderMode, "mode", settings.RenderMode, "single, tiles, jobs, or batched")
	flags.StringVar(&settings.AntiAliasing, "aa", settings.AntiAliasing, "none, fxaa, msaa2, msaa4, or ssaa")
	flags.IntVar(&settings.Width, "width", settings.Width, "viewport columns (0 fits terminal)")
	flags.IntVar(&settings.Height, "height", settings.Height, "viewport rows (0 fits terminal)")
	flags.Float64Var(&settings.FPS, "fps", settings.FPS, "target frames per second")
	flags.IntVar(&settings.Workers, "workers", settings.Workers, "CPU rendering workers")
	flags.IntVar(&settings.TileSize, "tile-size", settings.TileSize, "CPU tile size")
	flags.StringVar(&options.imageProtocol, "image-protocol", "", "texture preview pixel protocol: kitty or sixel")
	flags.IntVar(&options.demoPreview, "preview-demo", 0, fmt.Sprintf("render a texture preview of demo 1-%d and exit", len(demo.Presets)))
	flags.StringVar(&options.texturePreview, "preview-texture", "", "display a PNG, JPEG, or GIF as terminal cells")
	flags.BoolVar(&settings.ProceduralHUD, "procedural-hud", false, "generate a live HUD texture from game or simulation state")
	flags.StringVar(&options.hudPNG, "write-hud-png", "", "write the generated HUD as a new PNG file")
	flags.StringVar(&settings.HUDTexture, "hud-texture", "", "PNG, JPEG, or GIF overlay in the viewport")
	flags.BoolVar(&settings.SubcellSilhouettes, "subcell-silhouettes", false, "reconstruct subcell corners from scene depth")
	flags.StringVar(&settings.OverlayOutput, "overlay-output", settings.OverlayOutput, "text, half-block, quadrant, sextant, or braille")
	flags.StringVar(&settings.Color, "color", settings.Color, "auto, none, 16, 256, or truecolor")
	flags.Float64Var(&settings.FOVX, "fov-x", settings.FOVX, "horizontal camera FOV value")
	flags.Float64Var(&settings.FOVY, "fov-y", settings.FOVY, "vertical camera FOV value")
	flags.BoolVar(&settings.AutoOrbit, "auto-orbit", settings.AutoOrbit, "automatically orbit the scene")
	flags.BoolVar(&settings.ShowDebug, "debug", settings.ShowDebug, "show frame and camera status")
	flags.BoolVar(&settings.Profiling, "profiling", settings.Profiling, "collect frame timings")
	if err := flags.Parse(args); err != nil {
		return settings, options, err
	}
	if flags.NArg() > 0 {
		return settings, options, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	explicit := map[string]string{}
	flags.Visit(func(f *flag.Flag) { explicit[f.Name] = f.Value.String() })
	loaded, err := config.Load(options.path)
	if err != nil {
		if _, specified := explicit["config"]; specified || !os.IsNotExist(err) {
			return settings, options, fmt.Errorf("load %s: %w", options.path, err)
		}
		loaded = config.Default()
	}
	settings = loaded
	// Flag values retain pointers to settings fields, so only explicitly supplied
	// flags are applied again after loading the file.
	for name, value := range explicit {
		if err := flags.Set(name, value); err != nil {
			return settings, options, err
		}
	}
	if _, set := explicit["preview-demo"]; set && (options.demoPreview < 1 || options.demoPreview > len(demo.Presets)) {
		return settings, options, fmt.Errorf("-preview-demo must be between 1 and %d", len(demo.Presets))
	}
	if options.demoPreview != 0 && (options.texturePreview != "" || options.hudPNG != "") {
		return settings, options, fmt.Errorf("-preview-demo selects its own texture source")
	}
	if options.imageProtocol != "" && ((options.texturePreview == "" && options.demoPreview == 0) || (options.imageProtocol != "kitty" && options.imageProtocol != "sixel")) {
		return settings, options, fmt.Errorf("-image-protocol requires -preview-texture or -preview-demo and must be kitty or sixel")
	}
	return settings, options, settings.Validate()
}

// Run starts the renderer from YAML settings and explicit command-line overrides.
func Run() {
	settings, options, err := readCommand(os.Args[1:], os.Stderr)
	if err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, err)
		}
		return
	}
	if options.hudPNG != "" {
		if err := writeHUDPNG(options.hudPNG); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		return
	}
	if options.demoPreview != 0 {
		if err := previewDemo(options.demoPreview-1, options.imageProtocol, settings, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		return
	}
	if options.texturePreview != "" {
		if err := previewTexture(options.texturePreview, options.imageProtocol, settings, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		return
	}
	if options.cpuProfile != "" {
		file, err := os.Create(options.cpuProfile)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		defer file.Close()
		if err := pprof.StartCPUProfile(file); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		defer pprof.StopCPUProfile()
	}
	if options.memoryProfile != "" {
		defer func() {
			file, err := os.Create(options.memoryProfile)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
			defer file.Close()
			if err := pprof.WriteHeapProfile(file); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		}()
	}
	if options.playProject != "" {
		if err := runProjectPlayer(options.playProject, options.playerID, false, settings); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		return
	}
	if options.projectEditor || options.projectPath != "" {
		runtimeConfig := settings.EngineConfig()
		if err := terminal.ConfigureTerminal(&runtimeConfig, settings.Color); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		if err := runProjectEditor(settings, options.projectPath, ""); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		return
	}
	openSettings := options.settingsScreen
	for {
		// Validate terminal access before starting the launcher.
		runtimeConfig := settings.EngineConfig()
		if isTerminalBackend(runtimeConfig.Backend) {
			if err := terminal.ConfigureTerminal(&runtimeConfig, settings.Color); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
		}
		menu, err := showStartMenu(settings, options.path, openSettings)
		openSettings = false
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		settings = menu.settings
		if menu.playSample || menu.switchRoom || menu.example != "" {
			name := menu.example
			if menu.playSample {
				name = "pulse-dock"
			}
			if menu.switchRoom {
				name = "switch-room"
			}
			path := sampleProjectPath(name)
			if path == "" {
				fmt.Fprintln(os.Stderr, "Cannot locate examples/"+name)
			} else {
				if err := runPlayer(path, exampleProfiles[name], true, settings); err != nil {
					fmt.Fprintln(os.Stderr, err)
				}
			}
			continue
		}
		if menu.projectEditor {
			if err := runProjectEditor(settings, "", menu.editorAction); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
			continue
		}
		if !menu.start {
			return
		}
		for {
			runtimeConfig = settings.EngineConfig()
			if isTerminalBackend(runtimeConfig.Backend) {
				runtimeConfig.Width, runtimeConfig.Height = settings.TerminalViewport()
				if err := terminal.ConfigureTerminal(&runtimeConfig, settings.Color); err != nil {
					fmt.Fprintln(os.Stderr, err)
					return
				}
			}
			if !runEngine(settings.Demo-1, runtimeConfig, settings, options.frameTrace) {
				break
			}
			updated, restart, err := editSettings(settings, options.path)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
			settings = updated
			if !restart {
				break
			}
		}
	}
}
