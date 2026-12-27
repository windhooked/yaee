package main

import (
	"bytes"
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/windhooked/yaee/src/ui"
)

var (
	background = rgb(0x14171c)
	panel      = rgb(0x1e232b)
	raised     = rgb(0x2c333e)
	hovered    = rgb(0x3a4352)
	ink        = rgb(0xeceef2)
	muted      = rgb(0xa3adbb)
	amber      = rgb(0xffc94d)
	dark       = rgb(0x1b1504)

	// one color per cable, at most 13
	cables = []color.RGBA{
		rgb(0x6ea8fe), rgb(0xf78c6c), rgb(0x7bd88f), rgb(0xe58ff0), rgb(0xf2d45c),
		rgb(0x5cd6d6), rgb(0xff7a90), rgb(0xb5a1ff), rgb(0xb8d957), rgb(0xffb0d0),
		rgb(0x4fb99f), rgb(0xd9a066), rgb(0xb0bccb),
	}

	regular = font(goregular.TTF)
	bold    = font(gobold.TTF)
	mono    = font(gomono.TTF)
)

func rgb(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}

func font(ttf []byte) *text.GoTextFaceSource {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(ttf))
	if err != nil {
		panic(err) // the fonts are part of the program
	}
	return s
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	f := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return color.RGBA{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), 255}
}

// canvas draws in page units
type canvas struct {
	dst           *ebiten.Image
	scale, ox, oy float64
}

func (c canvas) at(x, y float64) (float32, float32) {
	return float32(x*c.scale + c.ox), float32(y*c.scale + c.oy)
}

func (c canvas) box(r ui.Rect, radius float64, clr color.Color) {
	x0, y0 := c.at(r.X, r.Y)
	x1, y1 := c.at(r.X+r.W, r.Y+r.H)
	d := float32(radius * c.scale)
	var p vector.Path
	p.MoveTo(x0+d, y0)
	p.ArcTo(x1, y0, x1, y1, d)
	p.ArcTo(x1, y1, x0, y1, d)
	p.ArcTo(x0, y1, x0, y0, d)
	p.ArcTo(x0, y0, x1, y0, d)
	p.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(clr)
	vector.FillPath(c.dst, &p, nil, op)
}

func (c canvas) disc(x, y, r float64, clr color.Color) {
	px, py := c.at(x, y)
	vector.FillCircle(c.dst, px, py, float32(r*c.scale), clr, true)
}

func (c canvas) ring(x, y, r, width float64, clr color.Color) {
	px, py := c.at(x, y)
	vector.StrokeCircle(c.dst, px, py, float32(r*c.scale), float32(width*c.scale), clr, true)
}

func (c canvas) line(x0, y0, x1, y1, width float64, clr color.Color) {
	ax, ay := c.at(x0, y0)
	bx, by := c.at(x1, y1)
	vector.StrokeLine(c.dst, ax, ay, bx, by, float32(width*c.scale), clr, true)
}

// chevron points along (dx, dy), which is a unit vector on one axis
func (c canvas) chevron(x, y, dx, dy, size float64, clr color.Color) {
	tx, ty := x+dx*size/2, y+dy*size/2
	for _, side := range []float64{-1, 1} {
		c.line(tx, ty, x-dx*size/2+side*dy*size, y-dy*size/2+side*dx*size, 2, clr)
	}
}

func (c canvas) text(s string, x, y, size float64, src *text.GoTextFaceSource, align text.Align, clr color.Color) {
	px, py := c.at(x, y)
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(px), float64(py))
	op.ColorScale.ScaleWithColor(clr)
	op.PrimaryAlign, op.SecondaryAlign = align, text.AlignCenter
	text.Draw(c.dst, s, &text.GoTextFace{Source: src, Size: size * c.scale}, op)
}

func (c canvas) label(s string, r ui.Rect, size float64, src *text.GoTextFaceSource, clr color.Color) {
	x, y := r.Center()
	c.text(s, x, y, size, src, text.AlignCenter, clr)
}

func (g *game) isHover(kind ui.Kind, index, dir int, key byte) bool {
	z := g.hover
	return z != nil && z.Kind == kind && z.Index == index && z.Dir == dir && z.Key == key
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(background)
	if g.layout == nil {
		return
	}
	c := canvas{screen, g.scale, g.ox, g.oy}
	l := g.layout

	c.text("Enigma", l.Title.X, l.Title.Y+l.Title.H/2, 24, bold, text.AlignStart, ink)
	for k, r := range l.Models {
		g.drawChoice(c, r, ui.Models[k].Name, k == g.m.Model(), g.isHover(ui.KindModel, k, 0, 0))
	}
	for k, r := range l.Tabs {
		g.drawChoice(c, r, ui.TabNames[k], k == g.tab, g.isHover(ui.KindTab, k, 0, 0))
	}
	g.drawReflector(c)
	for k := range l.Cards {
		g.drawRotor(c, k)
	}
	g.drawLamps(c)
	if l.Keys.W > 0 {
		g.drawKeys(c)
	}
	if l.Plugs.W > 0 {
		g.drawPlugs(c)
	}
	g.drawMessage(c)
}

func (g *game) drawChoice(c canvas, r ui.Rect, name string, chosen, hover bool) {
	fill, clr := panel, muted
	switch {
	case chosen:
		fill, clr = ink, background
	case hover:
		fill, clr = hovered, ink
	}
	c.box(r, 8, fill)
	c.label(name, r, 14, bold, clr)
}

func (g *game) drawReflector(c canvas) {
	r := g.layout.Reflector
	c.box(r, 10, panel)
	c.label("Reflector", ui.Rect{X: r.X, Y: r.Y + 6, W: r.W, H: 20}, 11.5, regular, muted)
	fill := raised
	if g.isHover(ui.KindReflector, 0, 1, 0) {
		fill = hovered
	}
	n := g.layout.ReflectorName
	c.box(ui.Rect{X: n.X + 5, Y: n.Y, W: n.W - 10, H: n.H}, 7, fill)
	c.label(g.m.ReflectorName(), n, 14, bold, ink)

	// name the rows of the rotor cards next to it
	if len(g.layout.Cards) > 0 {
		card := g.layout.Cards[0]
		_, y := card.Window.Center()
		c.text("Position", r.X+r.W/2, y, 11.5, regular, text.AlignCenter, muted)
		_, y = card.Ring.Center()
		c.text("Ring", r.X+r.W/2, y, 11.5, regular, text.AlignCenter, muted)
	}
}

func (g *game) drawRotor(c canvas, slot int) {
	card := g.layout.Cards[slot]
	c.box(card.Rect, 10, panel)

	arrow := func(kind ui.Kind, dir int, x, y, dx, dy float64) {
		clr := muted
		if g.isHover(kind, slot, dir, 0) {
			clr = amber
		}
		c.chevron(x, y, dx, dy, 5, clr)
	}
	sides := func(kind ui.Kind, r ui.Rect, s string, size float64) {
		_, y := r.Center()
		arrow(kind, -1, r.X+11, y, -1, 0)
		arrow(kind, 1, r.X+r.W-11, y, 1, 0)
		c.label(s, r, size, bold, ink)
	}
	sides(ui.KindRotor, card.Name, g.m.RotorName(slot), 14)
	ring := g.m.Ring(slot)
	s := string(rune(ring))
	if !g.layout.Narrow {
		s = fmt.Sprintf("%c %02d", ring, ring-'A'+1)
	}
	sides(ui.KindRing, card.Ring, s, 14)

	w := card.Window
	x, y := w.Center()
	letter := g.m.Window(slot)
	near := func(step int) string { return string(rune('A' + (int(letter-'A')+step+26)%26)) }
	face := ui.Rect{X: w.X + w.W/2 - 24, Y: y - 24, W: 48, H: 42}
	c.box(ui.Rect{X: face.X, Y: w.Y + 16, W: face.W, H: w.H - 32}, 8, raised)
	c.box(face, 6, ink)
	c.label(string(rune(letter)), face, 30, bold, background)
	c.text(near(-1), x, face.Y-9, 12, bold, text.AlignCenter, muted)
	c.text(near(1), x, face.Y+face.H+9, 12, bold, text.AlignCenter, muted)
	arrow(ui.KindStart, -1, x, w.Y+7, 0, -1)
	arrow(ui.KindStart, 1, x, w.Y+w.H-7, 0, 1)

	// once the rotors have moved, show where they started
	if g.m.Input() != "" && !g.layout.Narrow {
		c.text("start "+string(rune(g.m.Start(slot))), w.X+w.W-8, w.Y+8, 11, regular, text.AlignEnd, muted)
	}
}

func radius(cell ui.Rect) float64 { return math.Min(cell.W, cell.H) * 0.43 }

// board calls draw for every letter with the center and radius of its circle
func board(r ui.Rect, draw func(letter byte, x, y, radius float64)) {
	for _, row := range ui.Rows {
		for i := 0; i < len(row); i++ {
			cell, _ := r.Cell(row[i])
			x, y := cell.Center()
			draw(row[i], x, y, radius(cell))
		}
	}
}

func (g *game) drawLamps(c canvas) {
	board(g.layout.Lamps, func(letter byte, x, y, r float64) {
		fill, clr := panel, muted
		if letter == g.lamp && g.glow > 0.02 {
			for _, halo := range []float64{1.35, 1.2} {
				a := uint8(60 * g.glow)
				c.disc(x, y, r*halo, color.NRGBA{amber.R, amber.G, amber.B, a})
			}
			fill, clr = mix(panel, amber, g.glow), mix(muted, dark, g.glow)
		}
		c.disc(x, y, r, fill)
		c.text(string(rune(letter)), x, y, r*0.95, bold, text.AlignCenter, clr)
	})
}

func (g *game) drawKeys(c canvas) {
	in := g.m.Input()
	board(g.layout.Keys, func(letter byte, x, y, r float64) {
		down := g.held != nil && g.held.Kind == ui.KindKey && g.held.Key == letter ||
			g.typing && in != "" && in[len(in)-1] == letter
		fill, clr := raised, ink
		if down {
			fill, clr = ink, background
		} else if g.isHover(ui.KindKey, 0, 0, letter) {
			fill = hovered
		}
		c.disc(x, y, r, fill)
		c.ring(x, y, r, 1.5, muted)
		c.text(string(rune(letter)), x, y, r*0.95, bold, text.AlignCenter, clr)
	})
}

// cable connects two letters. In one row it runs below the letters, in a lane of
// its own, because a straight line would be hidden behind them. lanes counts the
// lanes in use for each row.
func (c canvas) cable(area ui.Rect, pair [2]byte, lanes map[float64]int, clr color.Color) {
	a, _ := area.Cell(pair[0])
	b, _ := area.Cell(pair[1])
	x0, y0 := a.Center()
	x1, y1 := b.Center()
	if y0 != y1 {
		c.line(x0, y0, x1, y1, 3, clr)
		return
	}
	const maxLanes = 4 // a row has at most nine letters
	lanes[y0]++
	r := radius(a)
	y := y0 + r + (a.H/2-r)*float64(lanes[y0])/maxLanes
	c.line(x0, y0, x0, y, 2, clr)
	c.line(x0, y, x1, y, 2, clr)
	c.line(x1, y, x1, y1, 2, clr)
}

func (g *game) drawPlugs(c canvas) {
	area := g.layout.Plugs
	hint := "Plugboard: pick two letters to connect them"
	if g.plug != 0 {
		hint = fmt.Sprintf("Plugboard: connect %c to which letter?", g.plug)
	}
	if !g.layout.Narrow {
		c.text(hint, area.X, area.Y-14, 13, regular, text.AlignStart, muted)
	}

	colors := map[byte]color.RGBA{}
	lanes := map[float64]int{}
	for k, p := range g.m.Plugs() {
		clr := cables[k%len(cables)]
		colors[p[0]], colors[p[1]] = clr, clr
		c.cable(area, p, lanes, clr)
	}
	board(area, func(letter byte, x, y, r float64) {
		fill, clr := panel, ink
		cable, connected := colors[letter]
		switch {
		case connected:
			fill, clr = cable, dark
		case letter == g.plug:
			fill, clr = amber, dark
		case g.isHover(ui.KindPlug, 0, 0, letter):
			fill = hovered
		}
		c.disc(x, y, r, fill)
		if !connected {
			c.ring(x, y, r, 1.5, muted)
			c.text(string(rune(letter)), x, y, r*0.85, bold, text.AlignCenter, clr)
			return
		}
		// name the other end too, so the cable does not depend on its color
		c.text(string(rune(letter)), x, y-r*0.24, r*0.85, bold, text.AlignCenter, clr)
		c.text(string(rune(g.m.Partner(letter))), x, y+r*0.5, r*0.62, regular, text.AlignCenter, clr)
	})
}

func (g *game) drawMessage(c canvas) {
	l := g.layout
	c.box(l.Message, 10, panel)
	g.drawText(c, l.Input, "Input", g.m.Input(), muted)
	g.drawText(c, l.Output, "Output", g.m.Output(), ink)
	if g.noticeFor > 0 {
		c.text(g.notice, l.Input.X+l.Input.W, l.Input.Y+8, 12, regular, text.AlignEnd, amber)
	} else if n := len(g.m.Input()); n > 0 {
		c.text(fmt.Sprintf("%d letters", n), l.Input.X+l.Input.W, l.Input.Y+8, 12, regular, text.AlignEnd, muted)
	}
	for k, r := range l.Buttons {
		fill := raised
		if g.isHover(ui.KindButton, k, 0, 0) {
			fill = hovered
		}
		c.box(r, 7, fill)
		c.label(ui.ButtonNames[k], r, 12.5, bold, ink)
	}
}

func (g *game) drawText(c canvas, r ui.Rect, name, s string, clr color.Color) {
	const size, lineHeight, charWidth = 14, 19, 14 * 0.6
	c.text(name, r.X, r.Y+8, 12, bold, text.AlignStart, muted)
	perLine := int((r.W/charWidth + 1) / 6)
	for k, line := range ui.Groups(s, perLine, int((r.H-20)/lineHeight)) {
		c.text(line, r.X, r.Y+20+lineHeight*(float64(k)+0.5), size, mono, text.AlignStart, clr)
	}
}
