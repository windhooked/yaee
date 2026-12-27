package ui

import "math"

type (
	Rect struct{ X, Y, W, H float64 }

	Kind int
	// Zone is a part of the screen that reacts to a click or tap
	Zone struct {
		Rect
		Kind  Kind
		Index int  // model, tab or rotor slot
		Dir   int  // 1 or -1
		Key   byte // letter on the keyboard or plugboard
	}
	// Card shows one rotor
	Card struct {
		Rect
		Name, Window, Ring Rect
	}
	// Layout places everything on a page of W by H units, which the front end
	// scales to the screen
	Layout struct {
		W, H   float64
		Narrow bool

		Title                    Rect
		Models, Tabs             []Rect
		Reflector, ReflectorName Rect
		Cards                    []Card
		Lamps, Keys, Plugs       Rect // Keys or Plugs is empty if its tab is hidden
		Message, Input, Output   Rect
		Buttons                  []Rect

		Zones []Zone
	}
)

const (
	KindModel Kind = iota
	KindTab
	KindReflector
	KindRotor
	KindStart
	KindRing
	KindKey
	KindPlug
	KindButton
)

// tabs of the narrow layout
const (
	TabKeys = iota
	TabPlugs
)

// buttons below the message
const (
	ButtonPaste = iota
	ButtonCopy
	ButtonUndo
	ButtonClear
)

var (
	TabNames    = []string{"Keyboard", "Plugboard"}
	ButtonNames = []string{"Paste", "Copy output", "Undo", "Clear"}

	// Rows is the order of the letters on the keyboard, lamps and plugboard
	Rows = []string{"QWERTZUIO", "ASDFGHJK", "PYXCVBNML"}
)

func (r Rect) Contains(x, y float64) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

func (r Rect) Center() (x, y float64) { return r.X + r.W/2, r.Y + r.H/2 }

func (r Rect) inset(d float64) Rect { return Rect{r.X + d, r.Y + d, r.W - 2*d, r.H - 2*d} }

// split divides a rectangle into n columns
func (r Rect) split(n int, gap float64) []Rect {
	w := (r.W - gap*float64(n-1)) / float64(n)
	out := make([]Rect, n)
	for k := range out {
		out[k] = Rect{r.X + float64(k)*(w+gap), r.Y, w, r.H}
	}
	return out
}

// Cell returns the space for a letter on a board, and false for other bytes
func (r Rect) Cell(letter byte) (Rect, bool) {
	w, h := r.W/9, r.H/float64(len(Rows))
	for k, row := range Rows {
		for i := 0; i < len(row); i++ {
			if row[i] == letter {
				indent := float64(9-len(row)) * w / 2
				return Rect{r.X + indent + float64(i)*w, r.Y + float64(k)*h, w, h}, true
			}
		}
	}
	return Rect{}, false
}

// NewLayout picks the layout for a screen of the given proportions
func NewLayout(width, height float64, slots, tab int) *Layout {
	l := &Layout{Narrow: width < height}
	var rotors Rect
	reflectorW, gap := 96.0, 12.0
	if l.Narrow {
		l.W, l.H = 400, 816
		reflectorW, gap = 60, 6
		l.Title = Rect{16, 8, 100, 40}
		l.Models = Rect{124, 10, 260, 36}.split(len(Models), 4)
		rotors = Rect{16, 58, 368, 206}
		l.Lamps = Rect{16, 276, 368, 132}
		l.Tabs = Rect{16, 418, 368, 34}.split(len(TabNames), 4)
		board := Rect{16, 460, 368, 156}
		if tab == TabPlugs {
			l.Plugs = board
		} else {
			l.Keys = board
		}
		l.Message = Rect{16, 626, 368, 178}
	} else {
		l.W, l.H = 1120, 700
		l.Title = Rect{32, 16, 130, 44}
		l.Models = Rect{172, 20, 330, 36}.split(len(Models), 4)
		rotors = Rect{32, 80, 600, 200}
		l.Lamps = Rect{32, 296, 600, 180}
		l.Keys = Rect{32, 492, 600, 180}
		l.Plugs = Rect{656, 104, 432, 216}
		l.Message = Rect{656, 344, 432, 328}
	}

	l.Reflector = Rect{rotors.X, rotors.Y, reflectorW, rotors.H}
	l.ReflectorName = Rect{rotors.X, rotors.Y + 28, reflectorW, 34}
	left := rotors.X + reflectorW + gap
	for _, r := range (Rect{left, rotors.Y, rotors.X + rotors.W - left, rotors.H}).split(slots, gap) {
		l.Cards = append(l.Cards, Card{
			Rect:   r,
			Name:   Rect{r.X, r.Y + 4, r.W, 34},
			Window: Rect{r.X, r.Y + 40, r.W, r.H - 90},
			Ring:   Rect{r.X, r.Y + r.H - 36, r.W, 34},
		})
	}

	body := l.Message.inset(12)
	buttons := Rect{body.X, body.Y + body.H - 34, body.W, 34}
	l.Buttons = buttons.split(len(ButtonNames), 6)
	half := (buttons.Y - body.Y - 8) / 2
	l.Input = Rect{body.X, body.Y, body.W, half}
	l.Output = Rect{body.X, body.Y + half, body.W, half}

	l.addZones()
	return l
}

func (l *Layout) addZones() {
	add := func(z Zone) { l.Zones = append(l.Zones, z) }
	for k, r := range l.Models {
		add(Zone{Rect: r, Kind: KindModel, Index: k})
	}
	for k, r := range l.Tabs {
		add(Zone{Rect: r, Kind: KindTab, Index: k})
	}
	add(Zone{Rect: l.ReflectorName, Kind: KindReflector, Dir: 1})
	for k, c := range l.Cards {
		// left half goes back, right half goes forward
		name, ring := c.Name.split(2, 0), c.Ring.split(2, 0)
		up := Rect{c.Window.X, c.Window.Y, c.Window.W, c.Window.H / 2}
		down := Rect{up.X, up.Y + up.H, up.W, up.H}
		add(Zone{Rect: name[0], Kind: KindRotor, Index: k, Dir: -1})
		add(Zone{Rect: name[1], Kind: KindRotor, Index: k, Dir: 1})
		add(Zone{Rect: up, Kind: KindStart, Index: k, Dir: -1})
		add(Zone{Rect: down, Kind: KindStart, Index: k, Dir: 1})
		add(Zone{Rect: ring[0], Kind: KindRing, Index: k, Dir: -1})
		add(Zone{Rect: ring[1], Kind: KindRing, Index: k, Dir: 1})
	}
	for _, row := range Rows {
		for i := 0; i < len(row); i++ {
			if l.Keys.W > 0 {
				r, _ := l.Keys.Cell(row[i])
				add(Zone{Rect: r, Kind: KindKey, Key: row[i]})
			}
			if l.Plugs.W > 0 {
				r, _ := l.Plugs.Cell(row[i])
				add(Zone{Rect: r, Kind: KindPlug, Key: row[i]})
			}
		}
	}
	for k, r := range l.Buttons {
		add(Zone{Rect: r, Kind: KindButton, Index: k})
	}
}

// At returns the zone at a point on the page
func (l *Layout) At(x, y float64) (Zone, bool) {
	for _, z := range l.Zones {
		if z.Contains(x, y) {
			return z, true
		}
	}
	return Zone{}, false
}

// Fit returns the scale and offset that center the page on a screen
func (l *Layout) Fit(width, height float64) (scale, x, y float64) {
	scale = math.Min(width/l.W, height/l.H)
	return scale, (width - l.W*scale) / 2, (height - l.H*scale) / 2
}
