# tyd promo film

Renders tyd's promo film in English and Simplified Chinese with
[NSGo Stage](https://github.com/nsgo-dev/nsgo-stage): eight scenes in a
1080×1512 portrait video, 30 FPS, 4944 frames (164.8 seconds), paced to the
soundtrack supplied at render time.

## Render

Needs Go 1.27.5, desktop graphics libraries, and FFmpeg libraries for MP4
encoding and for decoding the supplied track (Homebrew `ffmpeg` on macOS). The
reference render uses macOS system fonts, including CJK fallback for Chinese.

```sh
go run . -stills dist/stills               # key-frame PNGs for visual review; no BGM needed
go run . -bgm /path/to/heartbreak.wav      # dist/tyd-promo-en.mp4 and dist/tyd-promo-zh-Hans.mp4
go run . -bgm ... -langs en -out dist      # one language into a chosen directory
go test ./...
```

`-bgm` takes any stereo audio file; `audio.OpenSound` decodes it and the video
is encoded with that track as its only sound. The track must last 164.8 seconds
within 250 milliseconds, or the command exits with an error. The soundtrack is
not part of this repository and rendered media lands under the ignored `dist/`
directory.

NSGo Stage is not tagged yet, so `go.mod` pins it to commit `9d1be9f`. If a
module proxy cannot serve the new repository yet, fetch it directly:

```sh
GOPRIVATE='github.com/nsgo-dev/nsgo-stage/*' GOPROXY=direct go mod download
```

## Film

Eight scenes meet at 30-frame transitions whose midpoints land on frames
480/960/1650/2340/3000/3630/4290 (16/32/55/78/100/121/143 seconds); 32, 78 and
121 seconds match the track's verse, climax and coda and the climax is split
at its peak near 100 seconds.

| Time | Scene | Content |
|------|-------|---------|
| 0–16 s | Cover (poster at frame 0) | wordmark, positioning line, chips, terminal peek, repository |
| 16–32 s | Problem | the usual fate of remote shells, then tyd's assumption |
| 32–55 s | 01 Sessions | terminal transcript, caption, chips, process strip |
| 55–78 s | 02 Survive | `tyd down`/`tyd up` re-adopt the same session id, callout, process strip |
| 78–100 s | 03 Pairing & trust | host invite, token, peer accept, four trust cards |
| 100–121 s | 04 Transport & isolation | peer-to-host direct/relay diagram, four isolation cards |
| 121–143 s | 05 Why tyd | wordmark, the promise and positioning line, chips |
| 143–164.8 s | 06 Install | install line, platforms, repository and site, closing line |

## Layout

- `main.go`: flags, timeline cuts, language selection, stills and video output, `series`.
- `scenes.go`: the eight scenes, terminal transcripts and their animations.
- `look.go`: palette, typography helpers, cards, chips, backdrop glows.
- `locales.go`: every on-screen string per language.
- `main_test.go`: timeline, locale, BGM duration, on-screen strings, and render
  determinism checks.
