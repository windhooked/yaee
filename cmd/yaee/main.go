// Command yaee is an Enigma simulator. It runs on the desktop and, compiled to
// WebAssembly, in a browser.
package main

import (
	"fmt"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/windhooked/yaee/src/ui"
)

const (
	repeatDelay  = 24 // ticks before a held button repeats, at 60 per second
	repeatEvery  = 5
	lampMinTicks = 12 // a short tap must still be visible
	noticeTicks  = 240
)

type game struct {
	m      *ui.Machine
	layout *ui.Layout
	tab    int

	width, height float64 // screen in pixels
	scale, ox, oy float64 // page to screen

	plug byte // letter waiting for the other end of its cable

	// the control that is held down, by mouse, by touch or on the keyboard
	held     *ui.Zone
	heldFor  int
	touch    ebiten.TouchID
	touching bool
	heldKey  ebiten.Key
	typing   bool

	hover     *ui.Zone
	lamp      byte
	lampTicks int
	glow      float64

	notice    string
	noticeFor int

	keys    []ebiten.Key
	chars   []rune
	touches []ebiten.TouchID
}

func newGame() *game {
	return &game{m: ui.NewMachine(), width: 1120, height: 700}
}

func (g *game) Layout(int, int) (int, int) { panic("LayoutF is used instead") }

func (g *game) LayoutF(w, h float64) (float64, float64) {
	s := ebiten.Monitor().DeviceScaleFactor()
	g.width, g.height = w*s, h*s
	return g.width, g.height
}

func (g *game) arrange() {
	g.layout = ui.NewLayout(g.width, g.height, g.m.Slots(), g.tab)
	g.scale, g.ox, g.oy = g.layout.Fit(g.width, g.height)
}

func (g *game) zoneAt(px, py int) *ui.Zone {
	if z, ok := g.layout.At((float64(px)-g.ox)/g.scale, (float64(py)-g.oy)/g.scale); ok {
		return &z
	}
	return nil
}

func (g *game) Update() error {
	g.arrange()
	g.pasted()
	g.updatePointer()
	g.updateKeyboard()
	g.updateLamp()
	if g.noticeFor > 0 {
		g.noticeFor--
	}
	g.arrange() // the model or the tab may have changed
	setCopyText(g.m.Output())
	return nil
}

func (g *game) updatePointer() {
	g.hover = nil
	g.touches = inpututil.AppendJustPressedTouchIDs(g.touches[:0])
	switch {
	case g.held != nil:
		released := inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft)
		if g.touching {
			released = inpututil.IsTouchJustReleased(g.touch)
		}
		if released {
			g.held, g.touching = nil, false
			return
		}
		g.heldFor++
		repeats := g.held.Kind == ui.KindStart || g.held.Kind == ui.KindRing ||
			g.held.Kind == ui.KindButton && g.held.Index == ui.ButtonUndo
		if repeats && g.heldFor > repeatDelay && g.heldFor%repeatEvery == 0 {
			g.press(*g.held)
		}
	case len(g.touches) > 0:
		g.touch, g.touching = g.touches[0], true
		g.hold(g.zoneAt(ebiten.TouchPosition(g.touch)))
	default:
		z := g.zoneAt(ebiten.CursorPosition())
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			g.hold(z)
		}
		g.hover = z
	}
	shape := ebiten.CursorShapeDefault
	if g.hover != nil || g.held != nil {
		shape = ebiten.CursorShapePointer
	}
	ebiten.SetCursorShape(shape)
}

func (g *game) hold(z *ui.Zone) {
	g.held, g.heldFor = z, 0
	if z == nil {
		g.touching = false
		return
	}
	g.press(*z)
}

func (g *game) press(z ui.Zone) {
	if z.Kind != ui.KindPlug {
		g.plug = 0
	}
	switch z.Kind {
	case ui.KindModel:
		g.m.SetModel(z.Index)
	case ui.KindTab:
		g.tab = z.Index
		if g.tab == ui.TabPlugs {
			g.say("Pick two letters to connect them")
		}
	case ui.KindReflector:
		g.m.ChangeReflector(z.Dir)
	case ui.KindRotor:
		g.m.ChangeRotor(z.Index, z.Dir)
	case ui.KindStart:
		g.m.TurnStart(z.Index, z.Dir)
	case ui.KindRing:
		g.m.TurnRing(z.Index, z.Dir)
	case ui.KindKey:
		g.typeText(string(rune(z.Key)))
	case ui.KindPlug:
		g.pressPlug(z.Key)
	case ui.KindButton:
		switch z.Index {
		case ui.ButtonPaste:
			requestPaste()
		case ui.ButtonCopy:
			g.copyOutput()
		case ui.ButtonUndo:
			g.m.Undo()
		case ui.ButtonClear:
			g.m.Clear()
		}
	}
}

func (g *game) pressPlug(key byte) {
	switch {
	case g.plug == key:
		g.plug = 0
	case g.plug != 0:
		g.m.Connect(g.plug, key)
		g.plug = 0
	case g.m.Partner(key) != 0:
		g.m.Disconnect(key)
	default:
		g.plug = key
		if g.layout.Narrow { // the wide layout has a line of text for this
			g.say(fmt.Sprintf("Connect %c to which letter?", key))
		}
	}
}

func (g *game) copyOutput() {
	if g.m.Output() == "" {
		g.say("Nothing to copy yet")
		return
	}
	requestCopy(g.m.Output())
}

func (g *game) say(s string) { g.notice, g.noticeFor = s, noticeTicks }

func (g *game) typeText(s string) {
	if added, _ := g.m.Type(s); added > 0 {
		g.lamp, g.lampTicks = g.m.Lamp(), lampMinTicks
	} else if len(g.m.Input()) >= ui.MaxMessage {
		g.say("The message is full")
	}
}

// pasted takes over what the clipboard code has received since the last tick
func (g *game) pasted() {
	text, notice := takeClipboard()
	if notice != "" {
		g.say(notice)
	}
	if text == "" {
		return
	}
	g.plug = 0
	added, skipped := g.m.Type(text)
	s := fmt.Sprintf("Pasted %d letters", added)
	if skipped > 0 {
		s += fmt.Sprintf(", left out %d characters", skipped)
	}
	g.say(s)
}

func (g *game) updateKeyboard() {
	if g.typing && inpututil.IsKeyJustReleased(g.heldKey) {
		g.typing = false
	}
	// always read the characters, so that none are left for the next tick
	g.chars = ebiten.AppendInputChars(g.chars[:0])
	if ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta) || ebiten.IsKeyPressed(ebiten.KeyAlt) {
		return
	}
	if d := inpututil.KeyPressDuration(ebiten.KeyBackspace); d == 1 || d > repeatDelay && d%repeatEvery == 0 {
		g.m.Undo()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.plug = 0
	}
	// characters follow the keyboard layout of the user, keys do not. A held key
	// repeats its character, which a machine does not do.
	g.keys = inpututil.AppendJustPressedKeys(g.keys[:0])
	if len(g.keys) == 0 {
		return
	}
	for _, r := range g.chars {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
			g.plug = 0
			g.typeText(string(r))
			g.heldKey, g.typing = g.keys[len(g.keys)-1], true
		}
	}
}

// updateLamp keeps the lamp lit while its key is down, then fades it
func (g *game) updateLamp() {
	if g.lampTicks > 0 {
		g.lampTicks--
	}
	if g.lampTicks > 0 || g.typing || g.held != nil && g.held.Kind == ui.KindKey {
		g.glow = 1
	} else {
		g.glow *= 0.85
	}
}

func main() {
	ebiten.SetWindowTitle("Enigma")
	ebiten.SetWindowSize(1120, 700)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err := ebiten.RunGame(newGame()); err != nil {
		log.Fatal(err)
	}
}
