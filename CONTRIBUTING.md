# Contributing to Go(sic)

Thank you for your interest in Go(sic). Bug reports, fixes, translations,
performance work and new ideas are all welcome. This guide explains how the
project is built and what a good contribution looks like.

By taking part you agree to follow the [Code of Conduct](CODE_OF_CONDUCT.md).
To report a security problem, follow [SECURITY.md](SECURITY.md) instead of
opening a public issue.

## Principles

Go(sic) is a modern creative desktop application written entirely in Go. Its
visual identity is inspired by Nujabes. Its ASCII conversion engine stays
aesthetically neutral.

> The identity belongs to Go(sic). The work belongs to the user.

In practice:

- **The engine imposes no look.** By default a conversion keeps the image's
  exact colours on a white background. Pigment, wash, paper texture and margin
  are optional artistic effects and stay off by default. Presets that use
  them are marked `Artistic`.
- **The identity frames the work and never enters it.** The symbol, the
  pigment compositions and the typefaces live in the studio's chrome. They
  must never reach the canvas or an export.
- **Performance is a feature.** The interface caches its layers and repaints
  only what changed. A change must not make the app slower, either at rest or
  while panning.
- **Accessibility matters.** Text meets WCAG AA contrast on every surface, and
  actions are reachable from the keyboard.
- **Visual consistency.** New controls use the existing theme tokens, type
  faces, icons and widgets. Do not add one-off colours or styles.
- **Creative freedom.** Users decide how their work looks. Prefer options with
  neutral defaults over choices made for them.

**Discuss significant changes first.** Open an issue before you start on an
architectural change (a new package, a new dependency, a new rendering path),
an artistic change (identity, palette, typography, welcome screen) or a large
feature. Small fixes can go straight to a pull request.

## Development environment

You need **Go 1.27 or later**. The version is set in `go.mod`.

**Linux.** Ebitengine links against OpenGL and X11 through cgo. On
Debian or Ubuntu:

```bash
sudo apt install libgl1-mesa-dev libxrandr-dev libxcursor-dev libxinerama-dev \
  libxi-dev libxxf86vm-dev libasound2-dev pkg-config zenity
```

`zenity` provides the file dialogs. The clipboard uses `wl-clipboard` on
Wayland or `xclip` on X11.

**Windows.** No C toolchain is needed: Ebitengine builds without cgo there.
Paste uses PowerShell, which ships with Windows.

Windows support builds in CI but has not been tested on real hardware yet.
Reports from Windows users are especially valuable.

## Build and run

```bash
git clone https://github.com/<your-user>/go-sic.git
cd go-sic
go build -o gosic ./cmd/gosic
./gosic                  # welcome screen
./gosic photo.jpg        # open an image
./gosic -lang es         # force the interface language (en | es)
./gosic -h               # every option, including batch export
```

To check the Windows build from Linux:

```bash
GOOS=windows CGO_ENABLED=0 go build -o /dev/null ./cmd/gosic
```

Useful environment variables:

| Variable | Effect |
|---|---|
| `GOSIC_PERF=<seconds>` | Runs the performance benchmark and exits (see [Performance](#performance)). |
| `GOSIC_GL=es` | Uses OpenGL ES instead of desktop OpenGL on Linux. |
| `GOSIC_BRAND_OUT=<dir>` | With `go test ./internal/brand`, writes the symbol as SVG for review. |
| `GOSIC_SAMPLE_OUT=<dir>` | With `go test ./internal/sample`, writes the sample images as PNG. |

## Architecture

```
cmd/gosic          Entry point: flags, batch export, language, OpenGL choice
internal/core      The conversion engine
internal/render    Glyph atlases, canvas, PNG rasteriser, Kage shaders
internal/brand     The visual identity, described as geometry
internal/ui        The studio interface
internal/sample    Procedural sample images
assets             Embedded fonts and brand files
```

- **`internal/core`** turns a picture into a grid of glyphs. It handles
  sampling, tone, dithering, contours, glyph, dot and braille mapping,
  presets, and ANSI, HTML and SVG output. It is pure Go and must not import
  Ebitengine, `render`, `brand` or `ui`. That keeps it testable without a GPU
  and shared by the preview, every export and the batch mode.
- **`internal/render`** draws a grid with Ebitengine. It holds the glyph
  atlases, the canvas, the PNG rasteriser used by both export and preset
  previews, and the shaders (`pigment.kage`, `wash.kage`, `paper.kage`).
- **`internal/brand`** describes the identity as geometry: the symbol and the
  welcome composition, built from forms such as blobs, crescents, lenses and
  bands. It has no Ebitengine dependency and can write SVG.
- **`internal/ui`** is the studio. It is an immediate-mode interface:
  - Each widget runs twice per frame, once in `Update` to handle input and
    once in `Draw` to paint.
  - The chrome, the panel and the welcome page are cached in layers. These
    layers repaint only when their key changes (`layerKey`, `pageKey`).
  - If you add state that changes how a control looks, include it in the
    relevant key. Otherwise the screen will not update.
- **`internal/sample`** generates the sample images in code, so the project
  ships no third-party imagery.

### Interface text and translations

The interface is written in Spanish, and `internal/ui/i18n.go` maps each
visible Spanish string to English:

- **Translation is automatic.** The text primitives (`text`, `para`,
  `button`, `tabs`, toasts and tooltips) pass strings through `L()`.
- **Formatted text.** Translate the template, as in
  `fmt.Sprintf(L("Guardado en %s"), path)`.
- **A new visible string** needs an English entry in the `en` map. A missing
  entry shows in Spanish.
- **Never translate identity text.** "Go(sic)", the tagline, numbers, hex
  colours and glyph runs stay as they are.

### Platform-specific code

Platform-specific code goes in files named with `_windows.go` and the
`//go:build !windows` counterpart, as in `clipboard.go` and
`clipboard_windows.go`. Both builds must compile; CI checks Windows with
`CGO_ENABLED=0`.

## Coding conventions

- **Format and vet.** Run `gofmt` and keep `go vet ./...` clean.
- **Keep it standard.** Follow ordinary Go style: short functions, clear names
  and no unnecessary abstraction.
- **Comments.** Every package has a doc comment, and exported identifiers have
  one too. Comments explain *why*, not what the next line does.
- **Hot paths.** Avoid allocating in the per-frame path (`Update` and `Draw`).
  Cache work that does not change between frames.
- **Styling.** Use the tokens in `internal/ui/theme.go` for colour and type,
  and the existing widgets in `widgets.go` and the icons in `draw.go`.
- **Dependencies.** Adding one needs a discussion first. Today the project
  depends only on Ebitengine, zenity and `golang.org/x/image`.
- **Assets.** Only original work or assets under a compatible licence. Fonts
  must be under the SIL OFL, with the licence text in `assets/fonts/`. Do not
  commit copyrighted reference images, album art included.

## Testing

Before opening a pull request, run the same checks as CI, plus `gofmt`:

```bash
gofmt -l .               # must print nothing
go vet ./...
go test -race ./...
GOOS=windows CGO_ENABLED=0 go build -o /dev/null ./cmd/gosic
```

- **Engine and sample changes** (`core` and `sample`) need tests. Add or
  update them next to the code. `TestDefaultsKeepOriginalColour` guards the
  neutral defaults; do not weaken it.
- **Identity changes** (`brand`) keep the geometry tests passing. Check the
  result visually with `GOSIC_BRAND_OUT`.
- **Interface changes** (`ui`) are checked by hand: run the app, try the
  change in both languages (`-lang en` and `-lang es`), and attach a
  screenshot to the pull request.

### Performance

For changes to `render` or `ui`, compare the benchmark before and after:

```bash
GOSIC_PERF=4 ./gosic
```

It measures the welcome screen, a still work and a work panning at 2×, and
reports frames per second and CPU time per frame. Include both runs in the
pull request.

Compositors sometimes cap windows at 60 Hz, so CPU time per frame is the more
reliable figure.

## Workflow

Go(sic) uses a fork-based workflow:

1. **Fork** the repository on GitHub and clone your fork.
2. **Add the upstream** remote so you can stay current:
   ```bash
   git remote add upstream https://github.com/JuD4Mo/go-sic.git
   git fetch upstream
   ```
3. **Branch** from an up-to-date `main`, with a descriptive name:
   ```bash
   git switch -c fix/slider-wheel upstream/main
   ```
4. **Commit** in small, focused steps:
   - Write the subject in the imperative mood, under about 70 characters
     ("Add braille dithering", not "Added stuff").
   - Use the body to explain why the change was made.
5. **Rebase** on `upstream/main` before opening the pull request, so the
   history stays linear.
6. **Push** to your fork and open a pull request against `main`.

## Pull requests

- **Keep each pull request to one concern.** Several small pull requests are
  easier to review than one large one.
- **Fill in the template:**
  - what changed and why;
  - how you tested it;
  - screenshots for visual changes;
  - performance numbers for render or UI changes.
- **Link the related issue.** Significant changes should come out of a
  discussion in an issue.
- **CI must pass.** It checks vet, tests with the race detector, and the
  Windows build.
- **Expect review comments.** Address them with new commits; they can be
  squashed when the pull request is merged.
- **Licence.** By contributing, you agree that your work is released under
  the project's [MIT License](LICENSE).

## Releases

The maintainer publishes releases by pushing a `v*` tag. The
[release workflow](.github/workflows/release.yml) then builds the Linux and
Windows packages and attaches them to a GitHub release. Contributors do not
need to do anything for this.
