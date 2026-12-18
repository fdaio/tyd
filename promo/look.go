package main

import (
	"math"

	"github.com/nsgo-dev/nsgo-stage/motion"
	"github.com/nsgo-dev/nsgo/core"
)

// The palette follows the tyd site: a near-black terminal background,
// pale text and a single green accent.
var (
	ink     = core.RGB(0xe6ede8)
	code    = core.RGB(0xc9d8cc)
	muted   = core.RGB(0x8b978e)
	dim     = core.RGB(0x5f6b62)
	white   = core.RGB(0xffffff)
	bg      = core.RGB(0x080a09)
	panel   = core.RGB(0x101512)
	panel2  = core.RGB(0x141a16)
	termBg  = core.RGB(0x0b100d)
	lineCol = core.RGB(0x2e3830)
	green   = core.RGB(0x3ddc74)
	mint    = core.RGB(0x7ff0a6)
	teal    = core.RGB(0x2fc7a4)
	tealDim = core.RGB(0x1f7a4a)

	dotRed    = core.RGB(0xff7b73)
	dotYellow = core.RGB(0xffca57)
	dotGreen  = core.RGB(0x6bd484)
)

var (
	easeOut   = motion.Interpolation{Easing: core.Easing{Kind: core.EasingCubic, Mode: core.EaseModeOut}}
	easeInOut = motion.Interpolation{Easing: core.Easing{Kind: core.EasingCubic, Mode: core.EaseModeInOut}}
)

// appear is how far an element that starts entering on local frame at has
// come in, eased from 0 to 1 over two thirds of a second. Frames count
// from just before the middle of the scene's entering transition.
func appear(f motion.Frame, at float64) float32 {
	at += overlap/2 - 3
	return float32(f.Interpolate([]float64{at, at + 20}, []float64{0, 1}, easeOut))
}

// font returns the system font at size and weight.
func font(size float32, weight core.FontWeight) core.Font {
	return core.Font{Size: core.Points(size), Weight: weight}
}

// mono returns the fixed-pitch font at size.
func mono(size float32) core.Font {
	return core.Font{Size: core.Points(size), Family: core.FontMonospace}
}

// monoBold returns the bold fixed-pitch font at size.
func monoBold(size float32) core.Font {
	return core.Font{Size: core.Points(size), Weight: core.FontWeightBold, Family: core.FontMonospace}
}

// text draws s with its baseline at y, rising into place as a goes from 0 to 1.
func text(d *core.Drawing, f motion.Frame, s string, x, y float32, ft core.Font, c core.Color, align core.TextAlign, a float32) {
	if a <= 0 || s == "" {
		return
	}
	d.SetAlpha(a).SetTextAlign(align).SetFillColor(c)
	switch align {
	case core.TextAlignCenter:
		x -= d.MeasureText(s, ft) / 2
	case core.TextAlignRight, core.TextAlignEnd:
		x -= d.MeasureText(s, ft)
	}
	textAt(d, f, s, x, y+14*(1-a), ft, c)
	d.SetAlpha(1)
}

// textFit draws s like text, shrinking its font size if needed so it never
// exceeds maxW points in any language.
func textFit(d *core.Drawing, f motion.Frame, s string, x, y, maxW float32, ft core.Font, c core.Color, align core.TextAlign, a float32) {
	if a <= 0 || s == "" {
		return
	}
	if w := d.MeasureText(s, ft); w > maxW && maxW > 0 {
		ft.Size = core.Points(float32(ft.Size) * maxW / w)
	}
	text(d, f, s, x, y, ft, c, align, a)
}

// textAt draws s from x with its baseline at y as a picture in a box on
// whole pixels, so glyphs rasterize once and land where direct drawing would.
func textAt(d *core.Drawing, f motion.Frame, s string, x, y float32, ft core.Font, c core.Color) {
	if s == "" {
		return
	}
	size := float32(ft.Size)
	bx, by := snap(x-size/2), snap(y-1.5*size)
	picture(d, f, bx, by, d.MeasureText(s, ft)+size+1, 2.2*size+1, func(d *core.Drawing) {
		d.SetTextAlign(core.TextAlignLeft).SetFillColor(c).FillText(s, x-bx, y-by, ft)
	})
}

// snap returns v down to a whole pixel.
func snap(v float32) float32 { return float32(math.Floor(float64(v*scale))) / scale }

// picture draws what draw draws in a w by h point box at x, y, with d's
// transform and alpha, rasterized once as a motion picture.
func picture(d *core.Drawing, f motion.Frame, x, y, w, h float32, draw func(d *core.Drawing)) {
	d.DrawImage(f.Picture(w, h, draw), x, y)
}

// panelCard draws a rounded card with a soft shadow and a hairline border.
func panelCard(d *core.Drawing, f motion.Frame, x, y, w, h, r, a float32, fill, border core.Color) {
	if a <= 0 {
		return
	}
	const m = 44
	dy := 14 * (1 - a)
	d.Save().SetAlpha(a)
	picture(d, f, x-m, y-m+dy, w+2*m, h+2*m+16, func(d *core.Drawing) {
		d.SetShadow(core.RGBA(0x000000, 0.5), 0, 14, 30).
			SetFillColor(fill).BeginPath().RoundRect(m, m, w, h, r).Fill().
			SetShadow(core.RGBA(0, 0), 0, 0, 0).
			SetStrokeColor(border).SetLineWidth(1).BeginPath().RoundRect(m, m, w, h, r).Stroke()
	})
	d.Restore()
}

// box draws a small rounded rectangle with a hairline border.
func box(d *core.Drawing, f motion.Frame, x, y, w, h, r float32, fill, border core.Color, a float32) {
	if a <= 0 {
		return
	}
	const pad = 6
	oy := 14 * (1 - a)
	d.Save().SetAlpha(a)
	picture(d, f, x-pad, y-pad+oy, w+2*pad, h+2*pad, func(d *core.Drawing) {
		d.SetFillColor(fill).BeginPath().RoundRect(pad, pad, w, h, r).Fill().
			SetStrokeColor(border).SetLineWidth(1).BeginPath().RoundRect(pad, pad, w, h, r).Stroke()
	})
	d.Restore()
}

// chip draws s in a rounded capsule centered on (cx, cy) and returns its width.
func chip(d *core.Drawing, f motion.Frame, s string, cx, cy float32, ft core.Font, fill, border, color core.Color, a float32) float32 {
	if a <= 0 || s == "" {
		return 0
	}
	m := d.TextMetrics(s, ft)
	w := m.Width + 1.8*float32(ft.Size)
	h := 2.05 * float32(ft.Size)
	const pad = 10
	d.Save().SetAlpha(a)
	picture(d, f, cx-w/2-pad, cy-h/2-pad, w+2*pad, h+2*pad, func(d *core.Drawing) {
		d.SetFillColor(fill).BeginPath().RoundRect(pad, pad, w, h, h/2).Fill().
			SetStrokeColor(border).SetLineWidth(1).BeginPath().RoundRect(pad, pad, w, h, h/2).Stroke()
	})
	textAt(d, f, s, cx-m.Width/2, cy+(m.Ascent-m.Descent)/2, ft, color)
	d.Restore()
	return w
}

// chipRow draws words side by side centered on cx, each entering a little
// after the one before from frame at.
func chipRow(d *core.Drawing, f motion.Frame, words []string, cx, cy float32, ft core.Font, fill, border, color core.Color, at float64, step float64) {
	if len(words) == 0 {
		return
	}
	const gap = 8
	widths := make([]float32, len(words))
	total := float32(gap * (len(words) - 1))
	for i, w := range words {
		widths[i] = d.MeasureText(w, ft) + 1.8*float32(ft.Size)
		total += widths[i]
	}
	x := cx - total/2
	for i, word := range words {
		a := appear(f, at+step*float64(i))
		w := widths[i]
		chip(d, f, word, x+w/2, cy+8*(1-a), ft, fill, border, color, a)
		x += w + gap
	}
}

// chipRowStatic draws words side by side centered on cx at full alpha.
func chipRowStatic(d *core.Drawing, f motion.Frame, words []string, cx, cy float32, ft core.Font, fill, border, color core.Color) {
	const gap = 8
	widths := make([]float32, len(words))
	total := float32(gap * (len(words) - 1))
	for i, w := range words {
		widths[i] = d.MeasureText(w, ft) + 1.8*float32(ft.Size)
		total += widths[i]
	}
	x := cx - total/2
	for i, word := range words {
		w := widths[i]
		chip(d, f, word, x+w/2, cy, ft, fill, border, color, 1)
		x += w + gap
	}
}

// callout draws s in a green-tinted capsule centered on (cx, cy).
func callout(d *core.Drawing, f motion.Frame, s string, cx, cy, maxW float32, ft core.Font, a float32) {
	if a <= 0 || s == "" {
		return
	}
	m := d.TextMetrics(s, ft)
	if m.Width > maxW {
		ft.Size = core.Points(float32(ft.Size) * maxW / m.Width)
		m = d.TextMetrics(s, ft)
	}
	w := m.Width + 44
	h := float32(44)
	const pad = 12
	dy := 14 * (1 - a)
	d.Save().SetAlpha(a)
	picture(d, f, cx-w/2-pad, cy-h/2-pad+dy, w+2*pad, h+2*pad, func(d *core.Drawing) {
		d.SetFillColor(green.Faded(0.09)).BeginPath().RoundRect(pad, pad, w, h, h/2).Fill().
			SetStrokeColor(green.Faded(0.42)).SetLineWidth(1).BeginPath().RoundRect(pad, pad, w, h, h/2).Stroke()
	})
	text(d, f, s, cx, cy+(m.Ascent-m.Descent)/2, ft, ink, core.TextAlignCenter, a)
	d.Restore()
}

// sceneHeader draws a scene's eyebrow and two-line headline, entering one
// after another and auto-fitting each line to the canvas width.
func sceneHeader(d *core.Drawing, f motion.Frame, eyebrow string, lines ...string) {
	cx := float32(width) / scale / 2
	maxW := float32(width)/scale - 60
	text(d, f, eyebrow, cx, 88, monoBold(10.5), green, core.TextAlignCenter, appear(f, 0))
	for i, l := range lines {
		textFit(d, f, l, cx, 134+38*float32(i), maxW, font(30, core.FontWeightBold), ink, core.TextAlignCenter, appear(f, 3+3*float64(i)))
	}
}

// footer draws the small project line at the bottom of a scene.
func footer(d *core.Drawing, f motion.Frame, a float32) {
	text(d, f, "fdaio/tyd · Apache-2.0", float32(width)/scale/2, 706, mono(10), dim, core.TextAlignCenter, a)
}

// processStrip draws the process model as four connected boxes, with one
// box optionally highlighted.
func processStrip(d *core.Drawing, f motion.Frame, cx, y float32, a float32, highlight int) {
	if a <= 0 {
		return
	}
	labels := []string{"tyd CLI", "tyd up", "live-agent", "$SHELL"}
	ft := mono(10)
	widths := make([]float32, len(labels))
	total := float32(0)
	for i, l := range labels {
		widths[i] = d.MeasureText(l, ft) + 22
		total += widths[i]
	}
	const gap = 22
	total += gap * float32(len(labels)-1)
	x := cx - total/2
	oy := 14 * (1 - a)
	const h = float32(28)
	for i, l := range labels {
		w := widths[i]
		fill, border, color := panel2, lineCol, muted
		if i == highlight {
			fill, border, color = core.RGB(0x10261a), green.Faded(0.65), ink
		}
		d.Save().SetAlpha(a).
			SetFillColor(fill).BeginPath().RoundRect(x, y-h/2+oy, w, h, 9).Fill().
			SetStrokeColor(border).SetLineWidth(1).BeginPath().RoundRect(x, y-h/2+oy, w, h, 9).Stroke().
			Restore()
		text(d, f, l, x+w/2, y+3.5, ft, color, core.TextAlignCenter, a)
		x += w
		if i < len(labels)-1 {
			ax, ay := x+gap/2, y+oy
			d.Save().SetAlpha(a*0.85).SetStrokeColor(dim).SetLineWidth(1.2).SetLineCap(core.CapRound).
				BeginPath().MoveTo(ax-4, ay).LineTo(ax+3, ay).Stroke().
				SetFillColor(dim).BeginPath().MoveTo(ax+1.5, ay-3).LineTo(ax+4.5, ay).LineTo(ax+1.5, ay+3).ClosePath().Fill().
				Restore()
			x += gap
		}
	}
}

// look is a scene's backdrop: a vertical gradient and three luminous glow clouds.
type look struct {
	top, bottom core.Color
	glows       [3]glow
}

// glow is a soft light at a fraction of the frame's size.
type glow struct {
	x, y, r float64
	color   core.Color
}

var looks = []look{
	{core.RGB(0x0a100d), core.RGB(0x050807), [3]glow{
		{0.10, 0.12, 320, green},
		{0.92, 0.58, 330, teal},
		{0.24, 0.94, 300, tealDim},
	}},
	{core.RGB(0x090e0c), core.RGB(0x050807), [3]glow{
		{0.24, 0.20, 310, tealDim},
		{0.82, 0.70, 320, green},
		{0.20, 0.96, 290, teal},
	}},
	{core.RGB(0x0a0f0e), core.RGB(0x050807), [3]glow{
		{0.88, 0.16, 330, teal},
		{0.10, 0.72, 320, green},
		{0.74, 0.94, 300, tealDim},
	}},
	{core.RGB(0x0a100d), core.RGB(0x050807), [3]glow{
		{0.16, 0.20, 320, green},
		{0.90, 0.70, 330, teal},
		{0.50, 0.96, 290, tealDim},
	}},
	{core.RGB(0x0a0e10), core.RGB(0x050807), [3]glow{
		{0.86, 0.14, 330, teal},
		{0.12, 0.62, 330, green},
		{0.70, 0.96, 300, tealDim},
	}},
	{core.RGB(0x0b1110), core.RGB(0x050807), [3]glow{
		{0.50, 0.10, 340, green},
		{0.86, 0.54, 340, teal},
		{0.14, 0.90, 310, tealDim},
	}},
	{core.RGB(0x090e0c), core.RGB(0x050807), [3]glow{
		{0.30, 0.24, 310, green},
		{0.80, 0.76, 320, teal},
		{0.14, 0.92, 290, tealDim},
	}},
	{core.RGB(0x0a100d), core.RGB(0x050807), [3]glow{
		{0.50, 0.12, 340, green},
		{0.88, 0.82, 330, teal},
		{0.12, 0.78, 300, tealDim},
	}},
}

// noise moves the glows.
var noise = motion.NewNoise(7)

// backdrop fills the frame with the look of the scene showing, easing
// into the next look across each transition.
func backdrop(d *core.Drawing, f motion.Frame) {
	w, h := float64(f.Size.Width), float64(f.Size.Height)
	var at float64
	for i := 1; i < len(starts); i++ {
		mid := float64(starts[i] + overlap/2)
		at += f.Interpolate([]float64{mid - 24, mid + 24}, []float64{0, 1}, easeInOut)
	}
	i := min(int(at), len(looks)-2)
	k := at - float64(i)
	a, b := looks[i], looks[i+1]
	mix := func(x, y core.Color) core.Color {
		return motion.InterpolateColor(k, []float64{0, 1}, []core.Color{x, y})
	}
	lerp := func(x, y float64) float64 { return x + (y-x)*k }

	gradient := func(l look) {
		picture(d, f, 0, 0, float32(w), float32(h), func(d *core.Drawing) {
			d.SetFillGradient(core.CanvasLinear(0, 0, 0, float32(h),
				core.GradientStop{Offset: 0, Color: l.top},
				core.GradientStop{Offset: 1, Color: l.bottom})).
				FillRect(0, 0, float32(w), float32(h))
		})
	}
	gradient(a)
	if k > 0 {
		d.Save().SetAlpha(float32(k))
		gradient(b)
		d.Restore()
	}
	t := f.Seconds()
	for j := range 3 {
		g, n := a.glows[j], b.glows[j]
		x := lerp(g.x, n.x)*w + 26*noise.At2(t*0.2, float64(j))
		y := lerp(g.y, n.y)*h + 26*noise.At2(float64(j)+5, t*0.2)
		r := float32(lerp(g.r, n.r) * (1 + 0.045*math.Sin(t*1.3+float64(j))))
		glowAt(d, f, float32(x), float32(y), r, mix(g.color, n.color))
	}
}

// glowR is the radius the glows are rasterized at, the largest they grow.
const glowR = 400

// glowAt draws a soft light of radius r and color c centered on (x, y).
func glowAt(d *core.Drawing, f motion.Frame, x, y, r float32, c core.Color) {
	stops := func(c core.Color) []core.GradientStop {
		return []core.GradientStop{
			{Offset: 0, Color: c.Faded(0.26)},
			{Offset: 0.52, Color: c.Faded(0.11)},
			{Offset: 1, Color: c.Faded(0)},
		}
	}
	glow := f.Picture(2*glowR, 2*glowR, func(d *core.Drawing) {
		d.SetFillGradient(core.CanvasRadial(glowR, glowR, 0, glowR, glowR, glowR, stops(white)...)).
			FillRect(0, 0, 2*glowR, 2*glowR)
	})
	d.DrawTintedImageIn(glow, c, x-r, y-r, 2*r, 2*r)
}
