package main

import (
	"math"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo-stage/motion"
	"github.com/nsgo-dev/nsgo/core"
)

// Canonical strings shown on screen; tests check they match the CLI and docs.
const (
	installCommand = "curl -fsSL https://app.getfda.dev/install.sh | sh"
	repoURL        = "github.com/fdaio/tyd"
	siteURL        = "fdaio.github.io/tyd/"
	trustInvite    = "tyd invite"
	trustAccept    = "tyd accept TOKEN --as laptop"
)

// termLine is one line of a terminal card. An empty prompt marks output.
type termLine struct {
	prompt string
	text   string
	color  core.Color
	size   float32 // 0 uses the card's default size
}

// sessionLines is the transcript of the session scene, from the site's recorded run.
var sessionLines = []termLine{
	{"$ ", "tyd up", ink, 0},
	{"", "tyd listening unix ~/.tyd/tyd.sock", muted, 0},
	{"$ ", "tyd session create --detach", ink, 0},
	{"", "dcd4b2440a75cf11", green, 0},
	{"$ ", "tyd session send dcd4… 'echo hello-from-tyd\\n'", ink, 0},
	{"$ ", "tyd session read dcd4…", ink, 0},
	{"", "hello-from-tyd", green, 0},
}

// surviveLines is the survive transcript: the same session survives tyd down and tyd up.
var surviveLines = []termLine{
	{"$ ", "tyd down", ink, 0},
	{"", "daemon stopped", green, 0},
	{"", "live sessions keep running; run 'tyd up' to adopt them again", dim, 10.2},
	{"$ ", "tyd up", ink, 0},
	{"", "tyd listening unix ~/.tyd/tyd.sock", muted, 0},
	{"$ ", "tyd session list", ink, 0},
	{"", "SESSION           ALIAS  PEER  STATE     CREATED", dim, 10.2},
	{"", "dcd4b2440a75cf11         -     DETACHED  2026-11-11T08:29:31Z", green, 0},
	{"$ ", "tyd session send dcd4… 'echo still-alive-after-restart\\n'", ink, 0},
	{"$ ", "tyd session read dcd4…", ink, 0},
	{"", "still-alive-after-restart", green, 0},
}

// tile is one feature card: a short title and one detail line.
type tile struct {
	title, body string
}

// cover is the first scene and the poster: every word shows from frame 0,
// and only the cursor and glow clouds move.
func cover(d *core.Drawing, f motion.Frame, say Messages) {
	cx := float32(width) / scale / 2
	t := f.Seconds()

	chip(d, f, say.CoverEyebrow, cx, 66, mono(10), panel2, lineCol, muted, 1)

	glowAt(d, f, cx, 236, 300, green)

	wm := monoBold(128)
	tw := d.MeasureText("tyd", wm)
	const cw, gap = float32(16), float32(10)
	tx := cx - (tw+gap+cw)/2
	const baseline = float32(290)
	text(d, f, "tyd", tx, baseline, wm, ink, core.TextAlignLeft, 1)
	blink := float32(0.55 + 0.45*math.Cos(t*2*math.Pi*0.9))
	d.Save().SetAlpha(blink).SetFillColor(green).
		BeginPath().RoundRect(tx+tw+gap, baseline-94, cw, 100, 2).Fill().
		Restore()

	d.Save().SetFillColor(green).BeginPath().RoundRect(cx-18, 336, 36, 3, 1.5).Fill().Restore()

	textFit(d, f, say.CoverHeadline1, cx, 392, float32(width)/scale-64, font(25, core.FontWeightSemibold), ink, core.TextAlignCenter, 1)
	textFit(d, f, say.CoverHeadline2, cx, 427, float32(width)/scale-64, font(25, core.FontWeightSemibold), ink, core.TextAlignCenter, 1)
	textFit(d, f, say.CoverSubline, cx, 472, float32(width)/scale-44, font(14.5, core.FontWeightNormal), mint, core.TextAlignCenter, 1)

	chipRowStatic(d, f, []string{say.CoverChip1, say.CoverChip2, say.CoverChip3}, cx, 520, mono(10.5), panel2, lineCol, code)

	// A terminal peek strip shows the tool as a command line.
	const px, py, pw, ph = float32(176), float32(566), float32(352), float32(46)
	panelCard(d, f, cx-px, py, 2*px, ph, 13, 1, termBg, lineCol)
	ft := mono(11)
	prompt := "$ "
	promptW := d.MeasureText(prompt, ft)
	cmdW := d.MeasureText(say.CoverPeek, ft)
	x := cx - (promptW+cmdW)/2
	text(d, f, prompt, x, py+29, ft, green, core.TextAlignLeft, 1)
	text(d, f, say.CoverPeek, x+promptW, py+29, ft, ink, core.TextAlignLeft, 1)

	text(d, f, repoURL+" · Apache-2.0", cx, 700, mono(11), muted, core.TextAlignCenter, 1)
}

// problem states why tyd exists: the usual fate of remote shells, then the
// assumption tyd is built on.
func problem(d *core.Drawing, f motion.Frame, say Messages) {
	cx := float32(width) / scale / 2
	maxW := float32(width)/scale - 64
	text(d, f, say.ProblemEyebrow, cx, 88, monoBold(10.5), green, core.TextAlignCenter, appear(f, 0))

	textFit(d, f, say.ProblemLead1, cx, 300, maxW, font(22, core.FontWeightNormal), muted, core.TextAlignCenter, appear(f, 20))
	textFit(d, f, say.ProblemLead2, cx, 338, maxW, font(22, core.FontWeightNormal), muted, core.TextAlignCenter, appear(f, 28))

	la := appear(f, 116)
	d.Save().SetAlpha(la).SetFillColor(green.Faded(0.85)).BeginPath().
		RoundRect(cx-18, 392+14*(1-la), 36, 3, 1.5).Fill().Restore()

	textFit(d, f, say.ProblemClaim1, cx, 444, maxW, font(28, core.FontWeightBold), ink, core.TextAlignCenter, appear(f, 124))
	textFit(d, f, say.ProblemClaim2, cx, 486, maxW, font(28, core.FontWeightBold), ink, core.TextAlignCenter, appear(f, 134))
	footer(d, f, appear(f, 148))
}

// sessions is the session scene: one binary runs the daemon and the
// client, and a detached session answers send and read.
func sessions(d *core.Drawing, f motion.Frame, say Messages) {
	cx := float32(width) / scale / 2
	sceneHeader(d, f, say.SessionEyebrow, say.SessionTitle1, say.SessionTitle2)

	a := appear(f, 12)
	typed := terminalTyped(f, sessionLines, 40, 1.15)
	drawTerminal(d, f, 28, 206, 484, 246, "tyd — session", sessionLines, typed, mono(12.4), 25.5, 272, -1, a)

	textFit(d, f, say.SessionCaption, cx, 492, 464, font(13, core.FontWeightNormal), muted, core.TextAlignCenter, appear(f, 180))
	chipRow(d, f, []string{say.SessionPill1, say.SessionPill2, say.SessionPill3}, cx, 532, mono(11), panel2, lineCol, code, 196, 6)

	pa := appear(f, 214)
	text(d, f, say.ProcessLabel, cx, 578, mono(9.5), dim, core.TextAlignCenter, pa)
	processStrip(d, f, cx, 606, pa, 1)
	footer(d, f, appear(f, 226))
}

// survive is the survive scene: the daemon stops and starts again, and the
// same session id comes back detached and still answers.
func survive(d *core.Drawing, f motion.Frame, say Messages) {
	cx := float32(width) / scale / 2
	sceneHeader(d, f, say.SurviveEyebrow, say.SurviveTitle1, say.SurviveTitle2)

	a := appear(f, 12)
	typed := terminalTyped(f, surviveLines, 36, 1.7)
	drawTerminal(d, f, 28, 206, 484, 300, "tyd — session", surviveLines, typed, mono(11.4), 21.5, 268, 7, a)

	callout(d, f, say.SurviveCaption, cx, 550, 440, font(13.5, core.FontWeightSemibold), appear(f, 244))

	pa := appear(f, 276)
	text(d, f, say.ProcessLabel, cx, 594, mono(9.5), dim, core.TextAlignCenter, pa)
	processStrip(d, f, cx, 622, pa, 2)
	footer(d, f, appear(f, 290))
}

// pairing is the pairing scene: an invite on the host pairs a peer by token
// and establishes the trust controls of a paired session.
func pairing(d *core.Drawing, f motion.Frame, say Messages) {
	cx := float32(width) / scale / 2
	sceneHeader(d, f, say.PairEyebrow, say.PairTitle1, say.PairTitle2)

	// Host card.
	ha := appear(f, 12)
	panelCard(d, f, 28, 206, 484, 88, 16, ha, panel, lineCol)
	text(d, f, say.HostLabel, 48, 230, monoBold(9.5), green, core.TextAlignLeft, ha)
	textFit(d, f, say.HostSub, 492, 230, 300, font(10, core.FontWeightNormal), muted, core.TextAlignRight, ha)
	promptCmd(d, f, "$ ", trustInvite, 48, 268, mono(13), ink, ha)

	// Connector with the token chip.
	ca := appear(f, 24)
	dy := 14 * (1 - ca)
	d.Save().SetAlpha(ca).SetStrokeColor(dim).SetLineWidth(1.2).SetLineCap(core.CapRound).
		BeginPath().MoveTo(cx, 296+dy).LineTo(cx, 330+dy).Stroke().
		SetStrokeColor(dim).SetLineWidth(1.2).
		BeginPath().MoveTo(cx-4, 326+dy).LineTo(cx, 331+dy).LineTo(cx+4, 326+dy).Stroke().
		Restore()
	chip(d, f, "TOKEN", cx, 312+dy, mono(9), bg, lineCol, muted, ca)

	// Peer card.
	pa := appear(f, 36)
	panelCard(d, f, 28, 338, 484, 88, 16, pa, panel, lineCol)
	text(d, f, say.PeerLabel, 48, 362, monoBold(9.5), green, core.TextAlignLeft, pa)
	textFit(d, f, say.PeerSub, 492, 362, 300, font(10, core.FontWeightNormal), muted, core.TextAlignRight, pa)
	promptCmd(d, f, "$ ", trustAccept, 48, 400, mono(13), ink, pa)

	drawTiles(d, f, []tile{
		{say.PairTile1Title, say.PairTile1Body},
		{say.PairTile2Title, say.PairTile2Body},
		{say.PairTile3Title, say.PairTile3Body},
		{say.PairTile4Title, say.PairTile4Body},
	}, 446, 52, 8)
	chipRow(d, f, []string{say.PairPill1, say.PairPill2, say.PairPill3}, cx, 650, mono(10.5), panel2, lineCol, code, 92, 7)
	footer(d, f, appear(f, 108))
}

// transport is the transport scene: two peers meet over QUIC directly or
// through the relay, and the controls that keep the host isolated.
func transport(d *core.Drawing, f motion.Frame, say Messages) {
	cx := float32(width) / scale / 2
	sceneHeader(d, f, say.TransportEyebrow, say.TransportTitle1, say.TransportTitle2)

	// Peer box.
	pa := appear(f, 12)
	box(d, f, 28, 208, 484, 44, 12, panel, lineCol, pa)
	text(d, f, say.TransportPeerLabel, cx, 235, mono(11), ink, core.TextAlignCenter, pa)

	// Two transport paths between peer and host.
	ta := appear(f, 24)
	oy := 14 * (1 - ta)
	for _, tx := range []float32{144, 396} {
		for _, seg := range [][2]float32{{252, 272}, {340, 360}} {
			y0, y1 := seg[0]+oy, seg[1]+oy
			d.Save().SetAlpha(ta).SetStrokeColor(dim).SetLineWidth(1.2).SetLineCap(core.CapRound).
				BeginPath().MoveTo(tx, y0).LineTo(tx, y1).Stroke().
				SetStrokeColor(dim).SetLineWidth(1.2).
				BeginPath().MoveTo(tx-4, y1-5).LineTo(tx, y1).LineTo(tx+4, y1-5).Stroke().
				Restore()
		}
	}
	box(d, f, 28, 276, 232, 64, 14, termBg, green.Faded(0.5), ta)
	text(d, f, say.TransportDirectTitle, 44, 303, monoBold(11), ink, core.TextAlignLeft, ta)
	textFit(d, f, say.TransportDirectBody, 44, 325, 200, font(10.2, core.FontWeightNormal), muted, core.TextAlignLeft, ta)
	box(d, f, 280, 276, 232, 64, 14, panel2, lineCol, ta)
	text(d, f, say.TransportRelayTitle, 296, 303, monoBold(11), ink, core.TextAlignLeft, ta)
	textFit(d, f, say.TransportRelayBody, 296, 325, 200, font(10.2, core.FontWeightNormal), muted, core.TextAlignLeft, ta)

	// Host box.
	ha := appear(f, 36)
	box(d, f, 28, 364, 484, 44, 12, panel, lineCol, ha)
	text(d, f, say.TransportHostLabel, cx, 391, mono(11), ink, core.TextAlignCenter, ha)

	drawTiles(d, f, []tile{
		{say.TransportTile1Title, say.TransportTile1Body},
		{say.TransportTile2Title, say.TransportTile2Body},
		{say.TransportTile3Title, say.TransportTile3Body},
		{say.TransportTile4Title, say.TransportTile4Body},
	}, 428, 52, 8)
	chipRow(d, f, []string{say.TransportPill1, say.TransportPill2}, cx, 640, mono(10.5), panel2, lineCol, code, 92, 7)
	footer(d, f, appear(f, 108))
}

// resolve is the quiet coda scene: the film's promise echoed over the
// fading music before the install card.
func resolve(d *core.Drawing, f motion.Frame, say Messages) {
	cx := float32(width) / scale / 2
	t := f.Seconds()

	text(d, f, say.ResolveEyebrow, cx, 88, monoBold(10.5), green, core.TextAlignCenter, appear(f, 0))

	glowAt(d, f, cx, 172, 240, green)
	wm := monoBold(74)
	tw := d.MeasureText("tyd", wm)
	const cw, gap = float32(10), float32(7)
	tx := cx - (tw+gap+cw)/2
	const baseline = float32(196)
	wa := appear(f, 8)
	text(d, f, "tyd", tx, baseline, wm, ink, core.TextAlignLeft, wa)
	blink := float32(0.55 + 0.45*math.Cos(t*2*math.Pi*0.9))
	d.Save().SetAlpha(wa*blink).SetFillColor(green).
		BeginPath().RoundRect(tx+tw+gap, baseline-55+14*(1-wa), cw, 58, 2).Fill().
		Restore()

	maxW := float32(width)/scale - 60
	textFit(d, f, say.ResolveLead1, cx, 322, maxW, font(30, core.FontWeightBold), ink, core.TextAlignCenter, appear(f, 36))
	textFit(d, f, say.ResolveLead2, cx, 366, maxW, font(30, core.FontWeightBold), ink, core.TextAlignCenter, appear(f, 48))

	la := appear(f, 66)
	d.Save().SetAlpha(la).SetFillColor(green.Faded(0.9)).BeginPath().
		RoundRect(cx-18, 400+14*(1-la), 36, 3, 1.5).Fill().Restore()

	textFit(d, f, say.ResolveSub, cx, 452, maxW, font(16.5, core.FontWeightNormal), mint, core.TextAlignCenter, appear(f, 76))
	chipRow(d, f, []string{say.CoverChip1, say.CoverChip2, say.CoverChip3}, cx, 520, mono(11), panel2, lineCol, code, 92, 8)
	footer(d, f, appear(f, 110))
}

// ending is the last scene: the install line, the supported platforms and
// the repository and site addresses, held to the last frame.
func ending(d *core.Drawing, f motion.Frame, say Messages) {
	cx := float32(width) / scale / 2
	t := f.Seconds()

	text(d, f, say.EndingEyebrow, cx, 88, monoBold(10.5), green, core.TextAlignCenter, appear(f, 8))

	glowAt(d, f, cx, 172, 240, green)
	wm := monoBold(74)
	tw := d.MeasureText("tyd", wm)
	const cw, gap = float32(10), float32(7)
	tx := cx - (tw+gap+cw)/2
	const baseline = float32(196)
	wa := appear(f, 18)
	text(d, f, "tyd", tx, baseline, wm, ink, core.TextAlignLeft, wa)
	blink := float32(0.55 + 0.45*math.Cos(t*2*math.Pi*0.9))
	d.Save().SetAlpha(wa*blink).SetFillColor(green).
		BeginPath().RoundRect(tx+tw+gap, baseline-55+14*(1-wa), cw, 58, 2).Fill().
		Restore()

	textFit(d, f, say.EndingTitle, cx, 254, float32(width)/scale-60, font(26, core.FontWeightBold), ink, core.TextAlignCenter, appear(f, 30))

	// Install card.
	ia := appear(f, 44)
	panelCard(d, f, 36, 298, 468, 84, 20, ia, termBg, green.Faded(0.45))
	ft := mono(12.6)
	prompt := "$ "
	promptW := d.MeasureText(prompt, ft)
	cmdW := d.MeasureText(installCommand, ft)
	x0 := cx - (promptW+cmdW)/2
	promptCmd(d, f, prompt, installCommand, x0, 347, ft, ink, ia)

	chipRow(d, f, []string{say.EndingMeta1, say.EndingMeta2, say.EndingMeta3}, cx, 414, mono(10.5), panel2, lineCol, code, 62, 8)

	// Repository and site card.
	ra := appear(f, 78)
	panelCard(d, f, 36, 458, 468, 110, 20, ra, panel, lineCol)
	textFit(d, f, repoURL, cx, 508, 428, monoBold(15.5), mint, core.TextAlignCenter, ra)
	textFit(d, f, siteURL, cx, 540, 428, mono(12), muted, core.TextAlignCenter, ra)

	textFit(d, f, say.EndingTagline, cx, 630, 460, font(13, core.FontWeightNormal), muted, core.TextAlignCenter, appear(f, 96))
	footer(d, f, appear(f, 112))
}

// drawTiles draws a 2-column grid of feature cards starting at y0.
func drawTiles(d *core.Drawing, f motion.Frame, tiles []tile, y0 float32, at, step float64) {
	for i, t := range tiles {
		x := float32(28 + (i%2)*248)
		y := y0 + float32(i/2)*94
		a := appear(f, at+step*float64(i))
		panelCard(d, f, x, y, 236, 84, 16, a, panel, lineCol)
		d.Save().SetAlpha(a).SetFillColor(green).BeginPath().
			RoundRect(x+16, y+16+14*(1-a), 16, 2.5, 1.25).Fill().Restore()
		textFit(d, f, t.title, x+16, y+42, 204, font(13.5, core.FontWeightSemibold), ink, core.TextAlignLeft, a)
		textFit(d, f, t.body, x+16, y+64, 204, font(11, core.FontWeightNormal), muted, core.TextAlignLeft, a)
	}
}

// drawTerminal draws a terminal card and reveals its lines up to typed
// characters. highlight, when non-negative, tints that line once it starts.
func drawTerminal(d *core.Drawing, f motion.Frame, x, y, w, h float32, title string, lines []termLine, typed int, ft core.Font, lineH, firstBaseline float32, highlight int, a float32) {
	if a <= 0 {
		return
	}
	panelCard(d, f, x, y, w, h, 18, a, termBg, lineCol)
	oy := 14 * (1 - a)

	// Title bar: three dots, title, and a hairline divider.
	d.Save().SetAlpha(a)
	for i, c := range []core.Color{dotRed, dotYellow, dotGreen} {
		d.SetFillColor(c).BeginPath().Ellipse(x+22+14*float32(i), y+18+oy, 3.2, 3.2).Fill()
	}
	d.SetFillColor(lineCol).FillRect(x, y+32+oy, w, 1)
	d.Restore()
	text(d, f, title, x+84, y+22, mono(10), muted, core.TextAlignLeft, a)

	rem := typed
	cursorX, cursorY, cursorSize := x+18, firstBaseline, float32(ft.Size)
	for i, ln := range lines {
		if rem <= 0 && i > 0 {
			break
		}
		full := utf8.RuneCountInString(ln.prompt) + utf8.RuneCountInString(ln.text)
		take := min(rem, full)
		if take <= 0 {
			break
		}
		rem -= take
		base := firstBaseline + float32(i)*lineH
		lf := ft
		if ln.size > 0 {
			lf.Size = core.Points(ln.size)
		}
		if i == highlight {
			d.Save().SetAlpha(a).SetFillColor(green.Faded(0.11)).BeginPath().
				RoundRect(x+12, base+oy-float32(lf.Size)*1.05, w-24, lineH-3, 5).Fill().
				Restore()
		}
		px := x + 18
		if ln.prompt != "" {
			ps := prefixRunes(ln.prompt, min(take, utf8.RuneCountInString(ln.prompt)))
			text(d, f, ps, px, base, lf, green, core.TextAlignLeft, a)
			px += d.MeasureText(ps, lf)
		}
		ts := prefixRunes(ln.text, max(take-utf8.RuneCountInString(ln.prompt), 0))
		text(d, f, ts, px, base, lf, ln.color, core.TextAlignLeft, a)
		px += d.MeasureText(ts, lf)
		cursorX, cursorY, cursorSize = px+1.5, base, float32(lf.Size)
	}

	blink := float32(0.45 + 0.55*math.Cos(f.Seconds()*2*math.Pi*1.4))
	d.Save().SetAlpha(a*blink).SetFillColor(green).BeginPath().
		RoundRect(cursorX, cursorY+oy-cursorSize*0.85, 2.2, cursorSize*0.95, 1).Fill().
		Restore()
}

// terminalTyped returns how many characters of lines are visible on frame f,
// given a start frame and characters per frame.
func terminalTyped(f motion.Frame, lines []termLine, start, rate float64) int {
	total := 0
	for _, ln := range lines {
		total += utf8.RuneCountInString(ln.prompt) + utf8.RuneCountInString(ln.text)
	}
	typed := int(max(f.Exact-start, 0) * rate)
	return min(max(typed, 0), total)
}

// prefixRunes returns the first n runes of s.
func prefixRunes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	r := []rune(s)
	if n >= len(r) {
		return s
	}
	return string(r[:n])
}

// promptCmd draws a green prompt followed by a command in cmdColor and
// returns the end x position.
func promptCmd(d *core.Drawing, f motion.Frame, prompt, cmd string, x, y float32, ft core.Font, cmdColor core.Color, a float32) float32 {
	px := x
	if prompt != "" {
		text(d, f, prompt, px, y, ft, green, core.TextAlignLeft, a)
		px += d.MeasureText(prompt, ft)
	}
	if cmd != "" {
		text(d, f, cmd, px, y, ft, cmdColor, core.TextAlignLeft, a)
		px += d.MeasureText(cmd, ft)
	}
	return px
}
