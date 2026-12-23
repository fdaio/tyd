package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo-stage/audio"
	"github.com/nsgo-dev/nsgo-stage/motion"
)

var (
	soundOnce sync.Once
	soundVal  *audio.Sound
	soundErr  error
)

func testSound(t *testing.T) *audio.Sound {
	t.Helper()
	soundOnce.Do(func() {
		soundVal, soundErr = audio.Render(context.Background(), soundtrack(length()))
	})
	if soundErr != nil {
		t.Fatal(soundErr)
	}
	return soundVal
}

func TestSeriesAlignment(t *testing.T) {
	s := series(nil, in(languages[0]))
	if len(s.Scenes) != 5 {
		t.Fatalf("series has %d scenes, want 5", len(s.Scenes))
	}
	if s.Frames() != totalFrames {
		t.Fatalf("series lasts %d frames, want %d", s.Frames(), totalFrames)
	}
	got := make([]int, len(s.Scenes))
	for i := 1; i < len(s.Scenes); i++ {
		got[i] = got[i-1] + s.Scenes[i-1].Frames - overlap
	}
	if !reflect.DeepEqual(got, starts) {
		t.Fatalf("scene starts are %v, want %v", got, starts)
	}
	wantMid := []int{120, 240, 360, 480}
	for i := 1; i < len(starts); i++ {
		mid := starts[i] + overlap/2
		if mid != wantMid[i-1] {
			t.Errorf("transition %d midpoint is frame %d, want %d", i, mid, wantMid[i-1])
		}
		if mid%bar != 0 {
			t.Errorf("transition %d midpoint %d is not on a bar line", i, mid)
		}
	}
}

func TestFilmSpecAndLocales(t *testing.T) {
	if len(languages) != 2 || languages[0] != "en" || languages[1] != "zh-Hans" {
		t.Fatalf("languages are %v, want [en zh-Hans]", languages)
	}
	for _, lang := range languages {
		if _, ok := catalogs[lang]; !ok {
			t.Fatalf("no messages for %s", lang)
		}
		comp := film(nil, in(lang))
		if comp.Width != width || comp.Height != height || comp.FPS != fps || comp.Frames != totalFrames || comp.Scale != scale {
			t.Errorf("%s film is %dx%d fps %g frames %d scale %g", lang, comp.Width, comp.Height, comp.FPS, comp.Frames, comp.Scale)
		}
		if size := comp.Size(); float64(size.Width) != float64(width)/scale || float64(size.Height) != float64(height)/scale {
			t.Errorf("%s draws in %vx%v points, want %vx%v", lang, size.Width, size.Height, float64(width)/scale, float64(height)/scale)
		}
		say := in(lang)
		v := reflect.ValueOf(say)
		for i := range v.NumField() {
			if v.Field(i).String() == "" {
				t.Errorf("%s message %s is empty", lang, v.Type().Field(i).Name)
			}
		}
	}
	if in("en").CoverHeadline1 == in("zh-Hans").CoverHeadline1 {
		t.Error("English and Chinese messages are identical")
	}
}

func TestSoundtrackMatchesFilm(t *testing.T) {
	d := length()
	if d != 20*time.Second {
		t.Fatalf("film length is %v, want 20s", d)
	}
	if totalFrames != int(d.Seconds()*fps) {
		t.Fatalf("film frames %d do not match %v at %d fps", totalFrames, d, fps)
	}
	comp := soundtrack(d)
	if comp.Tempo != tempo || comp.Bars != bars {
		t.Fatalf("soundtrack is %g BPM over %d bars, want %d BPM over %d bars", comp.Tempo, comp.Bars, tempo, bars)
	}
	if len(harmony) != bars || len(tune) != bars {
		t.Fatalf("harmony has %d bars and tune has %d bars, want %d", len(harmony), len(tune), bars)
	}
	for i, barLine := range tune {
		total := 0.0
		for _, step := range strings.Fields(barLine) {
			_, lengthStr, ok := strings.Cut(step, ":")
			if !ok {
				t.Fatalf("tune bar %d step %q has no length", i, step)
			}
			beats, err := strconv.ParseFloat(lengthStr, 64)
			if err != nil {
				t.Fatalf("tune bar %d step %q: %v", i, step, err)
			}
			total += beats
		}
		if total != 4 {
			t.Errorf("tune bar %d lasts %v beats, want 4", i, total)
		}
	}
	sound := testSound(t)
	if sound.Duration() != d {
		t.Fatalf("soundtrack lasts %v, want %v", sound.Duration(), d)
	}
}

func TestOnScreenStrings(t *testing.T) {
	if installCommand != "curl -fsSL https://raw.githubusercontent.com/fdaio/tyd/main/scripts/install.sh | sh" {
		t.Errorf("install command is %q", installCommand)
	}
	if repoURL != "github.com/fdaio/tyd" || siteURL != "fdaio.github.io/tyd/" {
		t.Errorf("addresses are %q and %q", repoURL, siteURL)
	}
	text := func(lines []termLine) string {
		var b strings.Builder
		for _, ln := range lines {
			b.WriteString(ln.prompt)
			b.WriteString(ln.text)
			b.WriteByte('\n')
		}
		return b.String()
	}
	session := text(sessionLines)
	for _, want := range []string{
		"tyd up", "tyd session create --detach", "tyd session send", "tyd session read",
		"hello-from-tyd", "dcd4b2440a75cf11",
	} {
		if !strings.Contains(session, want) {
			t.Errorf("session transcript misses %q", want)
		}
	}
	survive := text(surviveLines)
	for _, want := range []string{
		"tyd down", "tyd up", "tyd session list", "DETACHED", "still-alive-after-restart",
		"dcd4b2440a75cf11",
	} {
		if !strings.Contains(survive, want) {
			t.Errorf("survive transcript misses %q", want)
		}
	}
	for _, want := range []string{trustInvite, trustAccept} {
		if want == "" {
			t.Error("empty trust command")
		}
	}
	if trustInvite != "tyd invite" || trustAccept != "tyd accept TOKEN --as laptop" {
		t.Errorf("trust commands are %q and %q", trustInvite, trustAccept)
	}
}

func TestStillRenderAndDeterminism(t *testing.T) {
	sound := testSound(t)
	posters := make(map[string]*image.RGBA, len(languages))
	for _, lang := range languages {
		comp := film(sound, in(lang))
		for _, idx := range []int{0, totalFrames - 1} {
			img, err := motion.Still(comp, idx, motion.Options{})
			if errors.Is(err, motion.ErrNoRenderer) {
				t.Skip(err)
			}
			if err != nil {
				t.Fatalf("%s frame %d: %v", lang, idx, err)
			}
			if img.Bounds().Dx() != width || img.Bounds().Dy() != height {
				t.Errorf("%s frame %d is %dx%d, want %dx%d", lang, idx, img.Bounds().Dx(), img.Bounds().Dy(), width, height)
			}
			again, err := motion.Still(comp, idx, motion.Options{})
			if err != nil {
				t.Fatalf("%s frame %d second render: %v", lang, idx, err)
			}
			if !bytes.Equal(img.Pix, again.Pix) {
				t.Errorf("%s frame %d is not deterministic", lang, idx)
			}
			var bright int
			for i := 0; i+3 < len(img.Pix); i += 4 {
				if img.Pix[i] > 160 && img.Pix[i+1] > 160 && img.Pix[i+2] > 160 {
					bright++
				}
			}
			if bright < 1500 {
				t.Errorf("%s frame %d has only %d bright pixels", lang, idx, bright)
			}
			if idx == 0 {
				posters[lang] = img
			}
		}
	}
	if len(posters) == len(languages) {
		var differ int
		a, b := posters[languages[0]], posters[languages[1]]
		for i := range a.Pix {
			if a.Pix[i] != b.Pix[i] {
				differ++
			}
		}
		if differ < 1000 {
			t.Errorf("posters differ in only %d channels", differ)
		}
	}
}

func TestTranscriptsCompleteByStillFrame(t *testing.T) {
	// Key frames 180 and 300 are local frame 70 of scenes 2 and 3; both
	// transcripts must be fully typed by then.
	for name, tc := range map[string]struct {
		lines     []termLine
		start     float64
		rate      float64
		wantTotal int
	}{
		"session": {sessionLines, 12, 4.2, 173},
		"survive": {surviveLines, 10, 7.0, 361},
	} {
		total := 0
		for _, ln := range tc.lines {
			total += utf8.RuneCountInString(ln.prompt) + utf8.RuneCountInString(ln.text)
		}
		if total != tc.wantTotal {
			t.Errorf("%s transcript has %d characters, want %d", name, total, tc.wantTotal)
		}
		if got := terminalTyped(motion.Frame{Exact: 70, Count: 140}, tc.lines, tc.start, tc.rate); got != total {
			t.Errorf("%s transcript shows %d of %d characters at local frame 70", name, got, total)
		}
	}
}

func TestTerminalHelpers(t *testing.T) {
	if got := prefixRunes("dcd4…abc", 5); got != "dcd4…" {
		t.Errorf("prefixRunes = %q, want %q", got, "dcd4…")
	}
	if got := prefixRunes("abc", 10); got != "abc" {
		t.Errorf("prefixRunes past end = %q", got)
	}
	if got := prefixRunes("abc", 0); got != "" {
		t.Errorf("prefixRunes zero = %q", got)
	}
}
