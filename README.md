<p align="center"><img src="assets/brand/symbol.svg" width="112" alt="Go(sic)'s symbol"></p>

<h1 align="center">Go(sic)</h1>
<p align="center"><em>Digital precision. Analog soul.</em><br>Any image, written in characters.</p>

Go(sic) is a desktop studio for ASCII and character art. Open or paste an
image, pick a character set or a preset, tune the tone and the colour, compare
the result with the original, and export it as PNG, SVG, HTML, ANSI or plain
text. It runs offline, with no browser and no account.

It is written in Go with [Ebitengine](https://ebitengine.org). Its visual
identity is inspired by the music and album art of Nujabes. The interface
speaks English and Spanish.

![Welcome](assets/screenshots/welcome.png)

| | |
|---|---|
| ![Workspace](assets/screenshots/workspace.png) | ![Presets](assets/screenshots/presets.png) |
| ![Compare with the original](assets/screenshots/compare.png) | ![Export](assets/screenshots/export.png) |

*Real screenshots of the running app (Linux, X11).*

## Features

- **Three techniques**: characters, halftone dots and braille, with **8 character
  sets** plus your own, typed in and applied as you write. Each set is marked as
  strict ASCII or Unicode.
- **Tone**: brightness, contrast, gamma, auto levels, invert, contour tracing and
  four dithering modes (none, Bayer, Floyd–Steinberg, Atkinson).
- **Colour**: the image's exact colours or a monochrome ink, saturation, and a
  background that can be any colour or transparent.
- **11 presets** with live previews of *your* image. They keep your column count.
- **Tools**: move, zoom, a draggable **compare** split, and an **eyedropper** that
  takes ink or background from the source.
- **Exports**: PNG (up to 8000 px wide), SVG (live text), self-contained HTML,
  24-bit ANSI and TXT. Text and ANSI can also be copied to the clipboard.
- **Input**: open, drag and drop, or **paste** an image from the clipboard.
- Undo and redo, values you can type, a resizable inspector, context menu,
  canvas mode, full screen and a cell grid.
- **Batch mode** from the command line, for scripts.
- **English and Spanish** interface, switchable while the app runs.

## Download

Get the latest build from [Releases](https://github.com/JuD4Mo/go-sic/releases):

- **Linux** (tested): `gosic-<version>-linux-amd64.tar.gz` → extract and run `./install.sh`
  (installs to `~/.local` and adds Go(sic) to the app menu; `./uninstall.sh` removes it).
- **Windows** (experimental, untested, unsigned): `gosic-<version>-windows-amd64.zip`.

## A neutral engine

> The identity belongs to Go(sic). The work belongs to you.

The conversion imposes no look. By default it keeps the image's exact colours
on a white background. Pigment, watercolour wash, paper texture and margin are
optional artistic effects, all switched off. The studio's own illustrations
never reach the canvas or an export.

## Build and run

Requirements: Go 1.27+. On Linux, also the Ebitengine dependencies and zenity
for the file dialogs:

```bash
sudo apt install libgl1-mesa-dev libxxf86vm-dev libasound2-dev zenity
```

Clipboard support on Linux uses `wl-clipboard` (Wayland) or `xclip` (X11).

Install the latest version with Go:

```bash
go install github.com/JuD4Mo/go-sic/cmd/gosic@latest
```

Or build from a clone:

```bash
go build -o gosic ./cmd/gosic
./gosic                  # welcome screen
./gosic photo.jpg        # open an image
./gosic -lang es         # force the language (en | es); default follows the system
```

Windows builds with the same command (`GOOS=windows go build ./cmd/gosic`). It
is not tested yet.

## Command line

With an export flag, Go(sic) renders and exits without opening a window:

```bash
./gosic -cols 160 -png out.png -svg out.svg -html out.html -ansi out.ans -txt out.txt photo.jpg
./gosic -color tinta -ink "#294B59" -bg "#F5F2E6" -style braille -png out.png photo.jpg
./gosic -transparent -png out.png photo.jpg
```

Run `./gosic -h` for every option.

## Keyboard shortcuts

Press <kbd>?</kbd> in the app for the full sheet.

| Action | Shortcut |
|---|---|
| Open / paste image | <kbd>Ctrl</kbd>+<kbd>O</kbd> / <kbd>Ctrl</kbd>+<kbd>V</kbd> (or drop a file) |
| Export PNG / TXT | <kbd>Ctrl</kbd>+<kbd>E</kbd> / <kbd>Ctrl</kbd>+<kbd>T</kbd> |
| Copy text / ANSI | <kbd>Ctrl</kbd>+<kbd>C</kbd> / <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>C</kbd> |
| Undo / redo | <kbd>Ctrl</kbd>+<kbd>Z</kbd> / <kbd>Ctrl</kbd>+<kbd>Y</kbd> |
| Zoom / fit / actual size | wheel, <kbd>Ctrl</kbd>+<kbd>+</kbd> <kbd>Ctrl</kbd>+<kbd>-</kbd> / <kbd>Ctrl</kbd>+<kbd>0</kbd> / <kbd>Ctrl</kbd>+<kbd>1</kbd> |
| Tools: move, zoom, compare, eyedropper | <kbd>V</kbd>, <kbd>Z</kbd>, <kbd>C</kbd>, <kbd>K</kbd> |
| Move from any tool | hold <kbd>Space</kbd> |
| Inspector tabs | <kbd>1</kbd> <kbd>2</kbd> <kbd>3</kbd> |
| Canvas mode / full screen | <kbd>F</kbd> or <kbd>Tab</kbd> / <kbd>F11</kbd> |
| Cell grid / FPS | <kbd>G</kbd> / <kbd>F3</kbd> |
| Context menu | right click on the canvas |

On a slider, click the value to type it (<kbd>Enter</kbd> confirms, <kbd>Esc</kbd>
cancels), use the arrow keys for fine steps, and double-click to reset it.

## Performance

`GOSIC_PERF=4 ./gosic` switches vsync off and measures three 4-second phases: the
welcome screen, a still work, and the work panned continuously at 2×. It prints
frames per second, CPU time per frame and the worst frame for each, then exits.
On an RTX 2060 it reaches about 3300, 930 and 670 fps, with about 0.2 ms of CPU
per frame. The interface layers are cached and repaint only when something
changes.

On Linux, Go(sic) prefers desktop OpenGL (GLX). With NVIDIA GPUs the OpenGL ES
path can fall back to Mesa's software renderer. If your system only works with
ES, run `GOSIC_GL=es ./gosic`.

## Architecture

| Package | Role |
|---|---|
| `internal/core` | The engine: sampling, tone, dithering, glyph mapping, presets and text formats (ANSI, HTML, SVG). Pure Go, no GPU. |
| `internal/render` | Glyph atlases, the canvas, PNG rasterising and the Kage shaders. |
| `internal/brand` | The identity as geometry: the symbol and the welcome composition. |
| `internal/ui` | The studio: an immediate-mode interface, views, history, clipboard and translations. |
| `internal/sample` | Procedural sample images, so no third-party imagery is needed. |

## Releasing

Releases are built by GitHub Actions (`.github/workflows/release.yml`) when a tag is pushed:

```bash
git tag -a v0.1.0 -m "Go(sic) v0.1.0"
git push origin v0.1.0
```

The workflow runs the tests, builds the Linux and Windows packages with the version
taken from the tag (`gosic -version`), and publishes them with `SHA256SUMS.txt`.
CI (`ci.yml`) runs the same checks on every push and pull request.

## Testing

```bash
go vet ./...
go test -race ./...
```

## Limitations

- Windows builds but is untested, and paste uses PowerShell there.
- No editing tools yet (pencil, eraser, selection), and no project files: a
  work is defined by its image and settings until you export it.
- Settings are not remembered between sessions.

## Contributing

Contributions are welcome, whether you fix a bug, translate the interface,
make the app faster, test it on Windows or propose a new idea. If this is your
first contribution to an open-source project, that is welcome too.

- Read [CONTRIBUTING.md](CONTRIBUTING.md) for the development setup, the
  architecture, the conventions and the pull request process.
- Use the [issue templates](https://github.com/JuD4Mo/go-sic/issues/new/choose)
  to report a bug or suggest a feature. Please discuss significant
  architectural or artistic changes in an issue before you start.
- Report security problems privately, as described in [SECURITY.md](SECURITY.md).
- Everyone taking part follows the [Code of Conduct](CODE_OF_CONDUCT.md).

Go(sic) has one rule above the others: the identity belongs to Go(sic), and
the work belongs to the user. Contributions should keep the app fast,
accessible, visually consistent and free for people to make their own art.

## License

Go(sic) is released under the [MIT License](LICENSE). The embedded typefaces are
under the SIL Open Font License 1.1 (see below).

## Credits

Built with Go, [Ebitengine](https://ebitengine.org), [zenity](https://github.com/ncruces/zenity)
and `golang.org/x/image`.
Typefaces: IBM Plex Mono, Source Sans 3 and Shippori Mincho (SIL OFL 1.1). License
texts are in [assets/fonts/](assets/fonts).

The name nods to Nujabes' *Luv(sic)*, and the visual direction is inspired by the
abstract, organic art of his records. Go(sic) is an independent personal project,
not affiliated with or endorsed by Nujabes, Hydeout Productions or the Go project.
All illustrations and sample images are original.
