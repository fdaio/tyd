# tyd promo film

Renders tyd's 20-second promo film in English and Simplified Chinese with
[NSGo Stage](https://github.com/nsgo-dev/nsgo-stage): frames drawn from their
time and a soundtrack written in Go, both rendered headless.

## Render

Needs Go 1.27.5, desktop graphics libraries, and FFmpeg libraries for MP4
encoding (Homebrew `ffmpeg` on macOS). The reference render uses macOS system
fonts, including CJK fallback for Chinese.

```sh
go run . -stills dist/stills   # key-frame PNGs for visual review
go run .                        # dist/tyd-promo-en.mp4 and dist/tyd-promo-zh-Hans.mp4
go run . -langs en -out dist    # one language into a chosen directory
go test ./...
```

NSGo Stage is not tagged yet, so `go.mod` pins it to commit `9d1be9f`. If a
module proxy cannot serve the new repository yet, fetch it directly:

```sh
GOPRIVATE='github.com/nsgo-dev/nsgo-stage/*' GOPROXY=direct go mod download
```

Rendered media lands under the ignored `dist/` directory and is not committed.

## Film

- 1080×1512 portrait, 30 FPS, 600 frames (20 seconds), drawn in 540×756 points.
- 120 BPM in 4/4: one bar is 60 frames. Five scenes of two bars join through
  20-frame transitions, so each transition midpoint lands on a bar line at
  frames 120, 240, 360 and 480.
- Scenes: cover, sessions (`tyd up` and a detached session), survive (`tyd down`
  and `tyd up` re-adopt the same session id), pairing and trust (`tyd invite`,
  `tyd accept`, approval gate, read-only watch, direct-or-relay transport,
  audit log), ending (install line, platforms, repository and site).
- Both languages share one `*audio.Sound` rendered once by `audio.Render`.

## Layout

- `main.go`: flags, language selection, stills and video output, `series`.
- `scenes.go`: the five scenes, terminal transcripts and their animations.
- `look.go`: palette, typography helpers, cards, chips, backdrop glows.
- `music.go`: chord progression, melody and arrangement for the ten bars.
- `locales.go`: every on-screen string per language.
- `main_test.go`: timing, locale, soundtrack, on-screen string, and render
  determinism checks.
