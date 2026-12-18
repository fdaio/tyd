// Command promo renders tyd's promo film in each language of its messages to
// dist/tyd-promo-<language>.mp4, or into the directory given: eight scenes in
// a 1080×1512 portrait video over the soundtrack supplied with -bgm.
package main

import (
	"context"
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo-stage/audio"
	"github.com/nsgo-dev/nsgo-stage/motion"
	"github.com/nsgo-dev/nsgo/core"
)

const (
	// width and height are the output pixels; scale is pixels per point.
	width  = 1080
	height = 1512
	scale  = 2
	fps    = 30
	// overlap is the transition length in frames; slow dissolves suit the music.
	overlap = 30
	// filmDuration is the length of the film and of the track supplied with -bgm.
	filmDuration = 164800 * time.Millisecond
	totalFrames  = 4944
	// bgmTolerance is how far a supplied track may differ from filmDuration.
	bgmTolerance = 250 * time.Millisecond
)

// cuts are the global frames where the scenes meet, at transition midpoints:
// 16, 32, 55, 78, 100, 121 and 143 seconds. 32s, 78s and 121s match the
// music's verse, climax and coda; the climax is split at its peak near 100s.
var cuts = []int{480, 960, 1650, 2340, 3000, 3630, 4290}

// starts are the global frames the scenes start on: each cut minus half a transition.
var starts = func() []int {
	out := make([]int, len(cuts)+1)
	for i := 1; i < len(out); i++ {
		out[i] = cuts[i-1] - overlap/2
	}
	return out
}()

// stillFrames are representative key frames for visual QA: the poster, one
// settled frame inside every scene, and the last frame.
var stillFrames = []struct {
	name  string
	index int
}{
	{"01-cover", 0},
	{"02-problem", 845},
	{"03-sessions", 1295},
	{"04-survive", 1985},
	{"05-pairing", 2625},
	{"06-transport", 3285},
	{"07-why", 3965},
	{"08-ending", 4725},
	{"09-ending-last", 4943},
}

func main() {
	langsFlag := flag.String("langs", "", "comma-separated subset of languages to render (default all)")
	stillsDir := flag.String("stills", "", "export key-frame PNGs for every scene to this directory and exit")
	outDir := flag.String("out", "dist", "output directory for rendered videos")
	bgmPath := flag.String("bgm", "", "audio file to use as the film soundtrack (required for video output)")
	flag.Parse()

	langs := languages
	if *langsFlag != "" {
		enabled := make(map[string]bool, len(languages))
		for _, l := range languages {
			enabled[l] = true
		}
		var picked []string
		for _, raw := range strings.Split(*langsFlag, ",") {
			l := strings.TrimSpace(raw)
			if l == "" {
				continue
			}
			if !enabled[l] {
				log.Fatalf("unknown language %q (available: %s)", l, strings.Join(languages, ", "))
			}
			picked = append(picked, l)
		}
		if len(picked) > 0 {
			langs = picked
		}
	}

	ctx := context.Background()
	if *stillsDir != "" {
		for _, lang := range langs {
			dir := filepath.Join(*stillsDir, lang)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				log.Fatal(err)
			}
			comp := film(nil, in(lang))
			for _, sf := range stillFrames {
				path := filepath.Join(dir, sf.name+".png")
				fmt.Println(path)
				img, err := motion.Still(comp, sf.index, motion.Options{})
				if err != nil {
					log.Fatal(err)
				}
				f, err := os.Create(path)
				if err != nil {
					log.Fatal(err)
				}
				if err := png.Encode(f, img); err != nil {
					f.Close()
					log.Fatal(err)
				}
				if err := f.Close(); err != nil {
					log.Fatal(err)
				}
			}
		}
		return
	}

	if *bgmPath == "" {
		log.Fatal("pass -bgm <audio file> to render videos")
	}
	sound, err := audio.OpenSound(*bgmPath)
	if err != nil {
		log.Fatal(err)
	}
	if d := sound.Duration(); !validBGMDuration(d) {
		log.Fatalf("-bgm lasts %v; the film is %v and needs a track within %v of it", d, filmDuration, bgmTolerance)
	}

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatal(err)
	}
	for _, lang := range langs {
		path := filepath.Join(*outDir, "tyd-promo-"+lang+".mp4")
		fmt.Println(path)
		err := motion.Video(ctx, film(sound, in(lang)), path, motion.Options{
			Progress: motion.ProgressBar(os.Stdout),
		})
		if err != nil {
			fmt.Println()
			log.Fatal(err)
		}
	}
}

// validBGMDuration reports whether a track lasts filmDuration within bgmTolerance.
func validBGMDuration(d time.Duration) bool {
	diff := d - filmDuration
	if diff < 0 {
		diff = -diff
	}
	return diff <= bgmTolerance
}

// film is the composition in say's language: a backdrop that drifts from
// each scene's colors to the next, under the scenes.
func film(sound *audio.Sound, say Messages) motion.Composition {
	s := series(say)
	return motion.Composition{
		Width: width, Height: height, FPS: fps, Frames: s.Frames(), Scale: scale,
		Background: bg,
		MotionBlur: motion.MotionBlur{Samples: 2},
		Sound:      sound,
		Draw: func(d *core.Drawing, f motion.Frame) {
			backdrop(d, f)
			s.Draw(d, f)
		},
	}
}

// series is the eight scenes joined by slow GPU-composited transitions.
func series(say Messages) motion.Series {
	in := func(scene func(*core.Drawing, motion.Frame, Messages)) func(*core.Drawing, motion.Frame) {
		return func(d *core.Drawing, f motion.Frame) { scene(d, f, say) }
	}
	order := []func(*core.Drawing, motion.Frame, Messages){
		cover, problem, sessions, survive, pairing, transport, resolve, ending,
	}
	bounds := append([]int{0}, append(cuts, totalFrames)...)
	scenes := make([]motion.Scene, len(order))
	for i, scene := range order {
		frames := bounds[i+1] - bounds[i] + overlap
		if i == 0 || i == len(order)-1 {
			frames -= overlap / 2
		}
		scenes[i] = motion.Scene{Frames: frames, Draw: in(scene)}
	}
	presents := []motion.Presentation{
		motion.BlurFade(22),
		motion.SoftWipe(motion.FromBottom, 0.28),
		motion.BlurFade(20),
		motion.SoftWipe(motion.FromRight, 0.26),
		motion.BlurFade(22),
		motion.SoftWipe(motion.FromBottom, 0.28),
		motion.BlurFade(24),
	}
	transitions := make([]motion.Transition, len(presents))
	for i, present := range presents {
		transitions[i] = motion.Transition{
			Frames: overlap, Timing: motion.LinearTiming(easeInOut), Present: present,
		}
	}
	return motion.Series{Scenes: scenes, Transitions: transitions}
}
