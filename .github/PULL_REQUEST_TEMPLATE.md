<!-- Thanks for contributing to Go(sic)! See CONTRIBUTING.md for the details. -->

## What and why

<!-- What does this change, and why is it needed? -->

Closes #

## Type of change

- [ ] Bug fix
- [ ] New feature
- [ ] Performance
- [ ] Interface or visual change
- [ ] Translation
- [ ] Documentation, build or CI

## How it was tested

<!-- Steps you followed, and on which systems (Linux X11 / Wayland, Windows). -->

## Screenshots

<!-- For interface changes: before and after, in English and in Spanish. -->

## Performance

<!-- For changes to internal/render or internal/ui: `GOSIC_PERF=4 ./gosic` before and after. -->

## Checklist

- [ ] `gofmt -l .` prints nothing, and `go vet ./...` is clean
- [ ] `go test -race ./...` passes
- [ ] The Windows build compiles (`GOOS=windows CGO_ENABLED=0 go build ./cmd/gosic`)
- [ ] New visible text has an English entry in `internal/ui/i18n.go`
- [ ] The conversion defaults stay neutral, and the identity does not reach the canvas or exports
- [ ] Significant architectural or artistic changes were discussed in an issue first
