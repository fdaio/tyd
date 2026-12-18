// Command promo renders tyd's promo film in each language of its messages
// to dist/tyd-promo-<language>.mp4, or into the directory given: five scenes
// in a 1080×1512 portrait video over a soundtrack written in Go.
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
	// bar is one 4/4 bar in frames at tempo: 2 seconds, 60 frames.
	bar         = 60
	overlap     = 20
	tempo       = 120
	bars        = 10
	totalFrames = bars * bar
)

// starts are the global frames the scenes start on. With two bars of frames
// per scene and 20-frame transitions, each transition midpoint lands on a bar
// line: frames 120, 240, 360 and 480.
var starts = []int{0, 110, 230, 350, 470}

// stillFrames are representative key frames for visual QA: the poster and
// one settled frame inside each scene.
var stillFrames = []struct {
	name  string
	index int
}{
	{"01-cover", 0},
	{"02-sessions", 180},
	{"03-survive", 300},
	{"04-trust", 420},
	{"05-ending", 599},
}

func main() {
	langsFlag := flag.String("langs", "", "comma-separated subset of languages to render (default all)")
	stillsDir := flag.String("stills", "", "export key-frame PNGs for every scene to this directory and exit")
	outDir := flag.String("out", "dist", "output directory for rendered videos")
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
	sound, err := audio.Render(ctx, soundtrack(length()))
	if err != nil {
		log.Fatal(err)
	}

	if *stillsDir != "" {
		for _, lang := range langs {
			dir := filepath.Join(*stillsDir, lang)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				log.Fatal(err)
			}
			comp := film(sound, in(lang))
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

// length is how long the film plays: its bars of music.
func length() time.Duration {
	return time.Duration(totalFrames) * time.Second / fps
}

// film is the composition in say's language: a backdrop that drifts from
// each scene's colors to the next, under the scenes.
func film(sound *audio.Sound, say Messages) motion.Composition {
	s := series(sound, say)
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

// series is the five scenes joined by GPU-composited transitions.
func series(sound *audio.Sound, say Messages) motion.Series {
	in := func(scene func(*core.Drawing, motion.Frame, Messages)) func(*core.Drawing, motion.Frame) {
		return func(d *core.Drawing, f motion.Frame) { scene(d, f, say) }
	}
	scenes := []motion.Scene{
		{Frames: 2*bar + overlap/2, Draw: in(cover)},
		{Frames: 2*bar + overlap, Draw: in(sessions)},
		{Frames: 2*bar + overlap, Draw: in(survive)},
		{Frames: 2*bar + overlap, Draw: in(trust)},
		{Frames: 2*bar + overlap/2, Draw: in(ending)},
	}
	presents := []motion.Presentation{
		motion.BlurFade(16),
		motion.SoftWipe(motion.FromBottom, 0.22),
		motion.BlurFade(18),
		motion.SoftWipe(motion.FromRight, 0.22),
	}
	transitions := make([]motion.Transition, len(presents))
	for i, present := range presents {
		transitions[i] = motion.Transition{
			Frames: overlap, Timing: motion.LinearTiming(easeInOut), Present: present,
		}
	}
	return motion.Series{Scenes: scenes, Transitions: transitions}
}
