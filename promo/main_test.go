package main

import (
	"bytes"
	"errors"
	"image"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo-stage/motion"
)

func TestSeriesAlignment(t *testing.T) {
	s := series(in(languages[0]))
	if len(s.Scenes) != 8 {
		t.Fatalf("series has %d scenes, want 8", len(s.Scenes))
	}
	if s.Frames() != totalFrames {
		t.Fatalf("series lasts %d frames, want %d", s.Frames(), totalFrames)
	}
	if totalFrames != 4944 {
		t.Fatalf("totalFrames is %d, want 4944", totalFrames)
	}
	if int(filmDuration)*fps/int(time.Second) != totalFrames {
		t.Fatalf("filmDuration %v at %d FPS is %d frames, want %d", filmDuration, fps, int(filmDuration)*fps/int(time.Second), totalFrames)
	}
	if got := time.Duration(totalFrames) * time.Second / fps; got != filmDuration {
		t.Fatalf("%d frames at %d FPS last %v, want %v", totalFrames, fps, got, filmDuration)
	}
	if filmDuration != 164800*time.Millisecond {
		t.Fatalf("filmDuration is %v, want 164.8s", filmDuration)
	}

	got := make([]int, len(s.Scenes))
	for i := 1; i < len(s.Scenes); i++ {
		got[i] = got[i-1] + s.Scenes[i-1].Frames - overlap
	}
	wantStarts := []int{0, 465, 945, 1635, 2325, 2985, 3615, 4275}
	if !reflect.DeepEqual(got, wantStarts) || !reflect.DeepEqual(starts, wantStarts) {
		t.Fatalf("scene starts are %v (starts %v), want %v", got, starts, wantStarts)
	}

	wantCuts := []int{480, 960, 1650, 2340, 3000, 3630, 4290}
	if !reflect.DeepEqual(cuts, wantCuts) {
		t.Fatalf("cuts are %v, want %v", cuts, wantCuts)
	}
	for i := 1; i < len(starts); i++ {
		mid := starts[i] + overlap/2
		if mid != wantCuts[i-1] {
			t.Errorf("transition %d midpoint is frame %d, want %d", i, mid, wantCuts[i-1])
		}
	}

	// Section cuts at 32s, 78s and 121s match the music's verse, climax
	// and coda; the climax is split at 100s.
	for frame, want := range map[int]time.Duration{
		480:  16 * time.Second,
		960:  32 * time.Second,
		1650: 55 * time.Second,
		2340: 78 * time.Second,
		3000: 100 * time.Second,
		3630: 121 * time.Second,
		4290: 143 * time.Second,
	} {
		if got := time.Duration(frame) * time.Second / fps; got != want {
			t.Errorf("cut frame %d is %v, want %v", frame, got, want)
		}
		if !contains(cuts, frame) {
			t.Errorf("cut frame %d missing from cuts", frame)
		}
	}
	if len(looks) != len(s.Scenes) {
		t.Errorf("looks has %d entries, want %d", len(looks), len(s.Scenes))
	}
}

func contains(xs []int, v int) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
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
	for _, pair := range [][2]string{
		{in("en").CoverHeadline1, in("zh-Hans").CoverHeadline1},
		{in("en").ProblemClaim1, in("zh-Hans").ProblemClaim1},
		{in("en").PairTile4Title, in("zh-Hans").PairTile4Title},
		{in("en").TransportTile2Title, in("zh-Hans").TransportTile2Title},
		{in("en").ResolveLead1, in("zh-Hans").ResolveLead1},
	} {
		if pair[0] == pair[1] {
			t.Errorf("English and Chinese messages are identical: %q", pair[0])
		}
	}
}

func TestStillFramesCoverEveryScene(t *testing.T) {
	if len(stillFrames) != 9 {
		t.Fatalf("stillFrames has %d entries, want 9", len(stillFrames))
	}
	s := series(in(languages[0]))
	covered := make(map[int]bool)
	prev := -1
	for _, sf := range stillFrames {
		if sf.index <= prev {
			t.Errorf("still %s index %d is not after %d", sf.name, sf.index, prev)
		}
		prev = sf.index
		if sf.index < 0 || sf.index >= totalFrames {
			t.Fatalf("still %s index %d is outside the film", sf.name, sf.index)
		}
		found := -1
		for i := range s.Scenes {
			if sf.index >= starts[i] && sf.index < starts[i]+s.Scenes[i].Frames {
				found = i
			}
		}
		if found < 0 {
			t.Fatalf("still %s index %d is in no scene", sf.name, sf.index)
		}
		covered[found] = true
		if sf.index != 0 && sf.index-starts[found] < 150 {
			t.Errorf("still %s index %d is not settled in scene %d (local frame %d)", sf.name, sf.index, found+1, sf.index-starts[found])
		}
	}
	if len(covered) != len(s.Scenes) {
		t.Errorf("still frames cover %d scenes, want %d", len(covered), len(s.Scenes))
	}
}

func TestTranscriptsCompleteByStillFrame(t *testing.T) {
	for name, tc := range map[string]struct {
		lines     []termLine
		start     float64
		rate      float64
		wantTotal int
	}{
		"session": {sessionLines, 40, 1.15, 173},
		"survive": {surviveLines, 36, 1.7, 361},
	} {
		total := 0
		for _, ln := range tc.lines {
			total += utf8.RuneCountInString(ln.prompt) + utf8.RuneCountInString(ln.text)
		}
		if total != tc.wantTotal {
			t.Errorf("%s transcript has %d characters, want %d", name, total, tc.wantTotal)
		}
		if got := terminalTyped(motion.Frame{Exact: 0, Count: 720}, tc.lines, tc.start, tc.rate); got != 0 {
			t.Errorf("%s transcript shows %d characters at local frame 0", name, got)
		}
		if got := terminalTyped(motion.Frame{Exact: 350, Count: 720}, tc.lines, tc.start, tc.rate); got != total {
			t.Errorf("%s transcript shows %d of %d characters at local frame 350", name, got, total)
		}
	}
}

func TestValidBGMDuration(t *testing.T) {
	for _, tc := range []struct {
		d    time.Duration
		want bool
	}{
		{164800 * time.Millisecond, true},
		{164797 * time.Millisecond, true},
		{164550 * time.Millisecond, true},
		{165050 * time.Millisecond, true},
		{164540 * time.Millisecond, false},
		{165060 * time.Millisecond, false},
		{5 * time.Second, false},
		{0, false},
	} {
		if got := validBGMDuration(tc.d); got != tc.want {
			t.Errorf("validBGMDuration(%v) = %v, want %v", tc.d, got, tc.want)
		}
	}
}

func TestOnScreenStrings(t *testing.T) {
	if installCommand != "curl -fsSL https://app.getfda.dev/install.sh | sh" {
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
	if trustInvite != "tyd invite" || trustAccept != "tyd accept TOKEN --as laptop" {
		t.Errorf("trust commands are %q and %q", trustInvite, trustAccept)
	}
}

func TestStillRenderAndDeterminism(t *testing.T) {
	posters := make(map[string]*image.RGBA, len(languages))
	for _, lang := range languages {
		comp := film(nil, in(lang))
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
