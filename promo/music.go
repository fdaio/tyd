package main

import (
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo-stage/audio"
	"github.com/nsgo-dev/nsgo-stage/audio/theory"
)

var (
	musicBox = &audio.Track{Name: "music box", Instrument: audio.MusicBox, Volume: 0.52, Pan: 0.16, Reverb: 0.50,
		Humanize: audio.Humanize{Timing: 0.006, Velocity: 0.04}}
	piano = &audio.Track{Name: "piano", Instrument: audio.Piano, Volume: 0.86, Pan: 0.05, Reverb: 0.32,
		Humanize: audio.Humanize{Timing: 0.008, Velocity: 0.05}}
	keys = &audio.Track{Name: "piano chords", Instrument: audio.Piano, Volume: 0.48, Pan: -0.14, Reverb: 0.30,
		Humanize: audio.Humanize{Timing: 0.008, Velocity: 0.06, Accent: 0.08}}
	glock = &audio.Track{Name: "glockenspiel", Instrument: audio.Glockenspiel, Volume: 0.26, Pan: 0.24, Reverb: 0.52,
		Humanize: audio.Humanize{Timing: 0.006, Velocity: 0.04}}
	flute = &audio.Track{Name: "flute", Instrument: audio.Flute, Volume: 0.58, Pan: 0.12, Reverb: 0.42,
		Humanize: audio.Humanize{Timing: 0.008, Velocity: 0.04}}
	harp = &audio.Track{Name: "harp", Instrument: audio.Harp, Volume: 0.48, Pan: -0.22, Reverb: 0.44,
		Humanize: audio.Humanize{Timing: 0.006, Velocity: 0.05}}
	bowed = &audio.Track{Name: "strings", Instrument: audio.Strings, Volume: 0.40, Reverb: 0.46,
		Humanize: audio.Humanize{Timing: 0.006, Velocity: 0.04}}
	bass = &audio.Track{Name: "bass", Instrument: audio.Bass, Volume: 0.62, Reverb: 0.10,
		Humanize: audio.Humanize{Timing: 0.006, Velocity: 0.06, Accent: 0.06}}
	drums = &audio.Track{Name: "drums", Instrument: audio.Drums, Volume: 0.42, Reverb: 0.16,
		Humanize: audio.Humanize{Timing: 0.005, Velocity: 0.05}}
)

// harmony is one chord per bar, two bars per scene.
var harmony = []string{
	"G", "A", "F#m7", "Bm7", "G", "A", "Em7", "A7", "Gmaj7", "D",
}

// tune is the melody by bar as pitch:beats, with - for a rest.
var tune = []string{
	"B5:.5 A5:.5 G5:.5 A5:.5 B5:1 D6:1",
	"C#6:.5 B5:.5 A5:.5 E5:.5 A5:2",
	"A5:.5 F#5:.5 A5:.5 B5:.5 C#6:1 A5:1",
	"B5:.5 D6:.5 B5:.5 A5:.5 F#5:2",
	"G5:.5 B5:.5 D6:.5 B5:.5 A5:1 B5:1",
	"C#6:.5 E6:.5 C#6:.5 B5:.5 A5:2",
	"G5:.5 E5:.5 G5:.5 B5:.5 A5:1 G5:1",
	"F#5:.5 A5:.5 C#6:.5 E6:.5 C#6:1 A5:1",
	"B5:.5 D6:.5 G6:.5 F#6:.5 E6:.5 D6:.5 B5:.5 A5:.5",
	"D6:2 A5:.5 F#5:.5 D5:1",
}

// tone is a melody note: its beat in the bar, its length in beats and its MIDI pitch.
type tone struct {
	beat, beats float64
	pitch       int
}

// melody returns the notes of bar i of the tune.
func melody(i int) []tone {
	var out []tone
	at := 0.0
	for _, step := range strings.Fields(tune[i]) {
		name, length, _ := strings.Cut(step, ":")
		beats, err := strconv.ParseFloat(length, 64)
		if err != nil {
			log.Fatalf("tune bar %d: %v", i, err)
		}
		if name != "-" {
			out = append(out, tone{at, beats, theory.Note(name)})
		}
		at += beats
	}
	return out
}

// progression parses the bar chords and voice-leads them before rendering.
func progression() []theory.Chord {
	flat := make([]theory.Chord, len(harmony))
	for i, s := range harmony {
		c, err := theory.ParseChord(s, 3)
		if err != nil {
			log.Fatal(err)
		}
		flat[i] = c
	}
	return theory.VoiceLeadProgression(flat, theory.Note("D3"), theory.Note("A4"))
}

// soundtrack is the film's music, exactly d long: a bright D-major piece
// whose scenes change on bar lines, opened by a music box, carried by piano
// and flute, and closed by a rolled final chord.
func soundtrack(d time.Duration) audio.Composition {
	voiced := progression()
	return audio.Composition{
		Tempo: tempo, Bars: bars,
		Tracks:   []*audio.Track{musicBox, piano, keys, glock, flute, harp, bowed, bass, drums},
		Duration: d, FadeIn: 30 * time.Millisecond, FadeOut: 1400 * time.Millisecond,
		Loudness: -14,
		Phrasing: audio.Phrasing{Swell: 0.10},
		Seed:     23,
		Compose: func(s *audio.Sheet, b audio.Bar) {
			i := b.Index
			c := voiced[i]

			// Melody: music box opens, piano carries the middle, flute lifts
			// the pairing scene, and piano with glockenspiel closes the film.
			for _, t := range melody(i) {
				switch {
				case i < 2:
					s.Note(musicBox, t.beat, t.beats, t.pitch, 0.78)
				case i >= 6 && i <= 7:
					s.Note(flute, t.beat, t.beats*0.95, t.pitch, 0.78)
				case i >= 8:
					s.Chord(piano, t.beat, t.beats*0.92, []int{t.pitch, t.pitch - 12}, 0.82)
					s.Note(glock, t.beat, t.beats, t.pitch, 0.56)
				default:
					s.Note(piano, t.beat, t.beats*0.92, t.pitch, 0.80)
					if i >= 4 {
						s.Note(glock, t.beat, t.beats, t.pitch, 0.50)
					}
				}
			}

			// Harp arpeggios in sixteenths: intro, survive scene, and ending.
			hv := 0.0
			switch {
			case i < 2:
				hv = 0.44
			case i == 4 || i == 5:
				hv = 0.36
			case i >= 8:
				hv = 0.42
			}
			if hv > 0 {
				s.Accompany(harp, 0, b.Beats, c, audio.Pattern{
					Style: audio.Arpeggio, Direction: audio.UpDown, Step: 0.25, Velocity: hv, Gate: 1,
				})
			}

			// Keys: broken chords from the session scene on, softer under the flute.
			if i >= 2 {
				kv := 0.52
				if i == 6 || i == 7 || i == bars-1 {
					kv = 0.42
				}
				s.Accompany(keys, 0, b.Beats, c, audio.Pattern{
					Style: audio.Broken, Step: 0.5, Velocity: kv, Pedal: true,
				})
			}

			// Strings: held chords from the survive scene to the ending.
			sv := 0.0
			switch {
			case i >= 4 && i <= 7:
				sv = 0.36
			case i == 8:
				sv = 0.44
			}
			if sv > 0 {
				s.Chord(bowed, 0, b.Beats, c.Notes, sv)
			}

			// Bass: enters after the intro, bouncing between root and octave.
			if i >= 2 && i < bars-1 {
				root := c.BassNote(2)
				if root < theory.Note("C2") {
					root += 12
				}
				for e, p := range []int{root, root, root + 12, root} {
					s.Note(bass, 0.5*float64(e), 0.42, p, 0.72-0.08*float64(e%2))
				}
			}
			if i == bars-1 {
				s.Note(bass, 0, 3, theory.Note("D2"), 0.72)
			}

			drumsFor(s, i)

			// A soft glockenspiel sparkle leads into each new scene.
			if i%2 == 1 && i < bars-2 {
				for k, n := range noteList("A6", "D7", "F#7", "A7") {
					s.Note(glock, 3.25+0.18*float64(k), 1, n, 0.28+0.04*float64(k))
				}
			}

			if i == bars-1 {
				// A last bright chord, rolled up the harp.
				for k, n := range noteList("D2", "A2", "D3", "F#3", "A3", "D4", "F#4", "A4", "D5", "F#5") {
					at := 0.06 * float64(k)
					s.Note(harp, at, 4-at, n, 0.58)
				}
				s.Chord(keys, 0, 4, noteList("D4", "F#4", "A4", "D5"), 0.52)
				s.Pedal(keys, 0, 4)
				s.Pedal(piano, 0, 4)
				s.Chord(bowed, 0, 4, noteList("D4", "F#4", "A4", "D5"), 0.42)
				s.Chord(musicBox, 0.5, 3, noteList("D6", "F#6", "A6", "D7"), 0.58)
			}
		},
	}
}

// drumsFor writes bar i's drums: a bell tree on each new scene, a light
// beat in the session scene, a fuller beat in the survive scene, a steady
// pulse under the flute, then a crash into the ending and on the last chord.
func drumsFor(s *audio.Sheet, i int) {
	if i%2 == 0 && i < bars-1 {
		s.Note(drums, 0, 2, audio.BellTree, 0.26)
	}
	switch {
	case i < 2:
	case i < 4:
		for e := 0.0; e < 4; e += 0.5 {
			s.Note(drums, e, 0.25, audio.ClosedHiHat, 0.24+0.09*float64(int(e*2+1)%2))
		}
		s.Note(drums, 0, 0.5, audio.Kick, 0.64)
		s.Note(drums, 2.5, 0.5, audio.Kick, 0.52)
		s.Note(drums, 1, 0.5, audio.SideStick, 0.42)
		s.Note(drums, 3, 0.5, audio.SideStick, 0.42)
	case i < 6:
		for e := 0.0; e < 4; e += 0.5 {
			hat := audio.ClosedHiHat
			if e == 3.5 {
				hat = audio.OpenHiHat
			}
			s.Note(drums, e, 0.25, hat, 0.24+0.09*float64(int(e*2+1)%2))
		}
		for _, k := range []float64{0, 1.5, 2.5} {
			s.Note(drums, k, 0.5, audio.Kick, 0.70)
		}
		for _, k := range []float64{1, 3} {
			s.Note(drums, k, 0.5, audio.Snare, 0.46)
			s.Note(drums, k, 0.5, audio.Clap, 0.26)
		}
	case i < 8:
		for e := 0.0; e < 4; e++ {
			s.Note(drums, e, 0.5, audio.Kick, 0.62)
			s.Note(drums, e+0.5, 0.25, audio.OpenHiHat, 0.22)
		}
		s.Note(drums, 1, 0.5, audio.Snare, 0.44)
		s.Note(drums, 3, 0.5, audio.Snare, 0.44)
	case i == 8:
		s.Note(drums, 0, 2, audio.Crash, 0.46)
		for e := 0.0; e < 4; e += 0.5 {
			hat := audio.ClosedHiHat
			if e == 3.5 {
				hat = audio.OpenHiHat
			}
			s.Note(drums, e, 0.25, hat, 0.24+0.09*float64(int(e*2+1)%2))
		}
		for _, k := range []float64{0, 1.5, 2.5} {
			s.Note(drums, k, 0.5, audio.Kick, 0.70)
		}
		for _, k := range []float64{1, 3} {
			s.Note(drums, k, 0.5, audio.Snare, 0.48)
			s.Note(drums, k, 0.5, audio.Clap, 0.26)
		}
	case i == bars-1:
		s.Note(drums, 0, 2, audio.Crash, 0.44)
		s.Note(drums, 0, 1, audio.Kick, 0.64)
	}
}

// noteList returns the MIDI numbers of note names.
func noteList(names ...string) []int {
	out := make([]int, len(names))
	for i, n := range names {
		out[i] = theory.Note(n)
	}
	return out
}
