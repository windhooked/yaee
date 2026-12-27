// Package ui holds the state and the screen layout of the simulator. It does
// not draw anything, so it has no graphics dependency.
package ui

import (
	"github.com/windhooked/yaee/src/enigma"
)

// MaxMessage limits the message, because every change encodes it again
const MaxMessage = 20000

type (
	Reflector struct {
		Name   string
		Wiring string
	}
	// Model is a type of Enigma with the parts that fit it
	Model struct {
		Name       string
		Rotors     []string // choices for the three moving rotors
		Greek      []string // choices for the fourth rotor, if there is one
		Reflectors []Reflector
		reflector  int // default
	}
	// Machine is a configured Enigma and its message. Slots are numbered as seen
	// on the machine, from the left (slowest) to the right (fastest).
	//
	// The message is always encoded from the start position, so changing a setting
	// updates the output of the message that is already there.
	Machine struct {
		model     int
		rotors    []string
		rings     []byte
		start     []byte
		reflector int
		plugs     [enigma.CharacterSetCount]byte // partner letter, 0 if unplugged

		input  []byte
		output string
		window []byte
	}
)

var (
	armyRotors = []string{"I", "II", "III", "IV", "V"}
	navyRotors = []string{"I", "II", "III", "IV", "V", "VI", "VII", "VIII"}

	Models = []Model{
		{
			Name:       "Enigma I",
			Rotors:     armyRotors,
			Reflectors: []Reflector{{"A", enigma.UKW_A}, {"B", enigma.UKW_B}, {"C", enigma.UKW_C}},
			reflector:  1,
		},
		{
			Name:       "M3",
			Rotors:     navyRotors,
			Reflectors: []Reflector{{"B", enigma.UKW_B}, {"C", enigma.UKW_C}},
		},
		{
			Name:       "M4",
			Rotors:     navyRotors,
			Greek:      []string{enigma.W_Beta.Name, enigma.W_Gamma.Name},
			Reflectors: []Reflector{{"B thin", enigma.UKW_Bruno}, {"C thin", enigma.UKW_Casar}},
		},
	}
)

const movingRotors = 3

func NewMachine() *Machine {
	m := &Machine{
		rotors:    []string{"I", "II", "III"},
		rings:     []byte("AAA"),
		start:     []byte("AAA"),
		reflector: Models[0].reflector,
	}
	m.encode()
	return m
}

func (m *Machine) Model() int               { return m.model }
func (m *Machine) Slots() int               { return len(m.rotors) }
func (m *Machine) Ring(slot int) byte       { return m.rings[slot] }
func (m *Machine) Start(slot int) byte      { return m.start[slot] }
func (m *Machine) Window(slot int) byte     { return m.window[slot] }
func (m *Machine) ReflectorName() string    { return Models[m.model].Reflectors[m.reflector].Name }
func (m *Machine) Partner(letter byte) byte { return m.plugs[letter-'A'] }
func (m *Machine) Input() string            { return string(m.input) }
func (m *Machine) Output() string           { return m.output }

// RotorName returns the name as shown to the user
func (m *Machine) RotorName(slot int) string {
	switch name := m.rotors[slot]; name {
	case enigma.W_Beta.Name:
		return "Beta"
	case enigma.W_Gamma.Name:
		return "Gamma"
	default:
		return name
	}
}

// SetModel changes the type of machine and keeps every setting that still fits
func (m *Machine) SetModel(model int) {
	if model == m.model {
		return
	}
	next := Models[model]
	first := len(m.rotors) - movingRotors
	rotors, rings, start := m.rotors[first:], m.rings[first:], m.start[first:]
	for _, name := range rotors {
		if indexOf(next.Rotors, name) < 0 {
			rotors = []string{"I", "II", "III"}
			break
		}
	}
	if len(next.Greek) > 0 {
		rotors = append([]string{next.Greek[0]}, rotors...)
		rings = append([]byte{'A'}, rings...)
		start = append([]byte{'A'}, start...)
	}
	m.model, m.rotors, m.rings, m.start = model, rotors, rings, start
	m.reflector = next.reflector
	m.encode()
}

// choices returns the rotors that fit in a slot
func (m *Machine) choices(slot int) []string {
	if model := Models[m.model]; len(m.rotors)-slot > movingRotors {
		return model.Greek
	} else {
		return model.Rotors
	}
}

// ChangeRotor picks the next (1) or previous (-1) rotor for a slot. There is
// only one of each, so a rotor that is in use swaps places.
func (m *Machine) ChangeRotor(slot, dir int) {
	names := m.choices(slot)
	n := len(names)
	name := names[(indexOf(names, m.rotors[slot])+dir+n)%n]
	if used := indexOf(m.rotors, name); used >= 0 {
		m.rotors[used] = m.rotors[slot]
	}
	m.rotors[slot] = name
	m.encode()
}

func (m *Machine) ChangeReflector(dir int) {
	n := len(Models[m.model].Reflectors)
	m.reflector = (m.reflector + dir + n) % n
	m.encode()
}

func (m *Machine) TurnRing(slot, dir int) {
	m.rings[slot] = turn(m.rings[slot], dir)
	m.encode()
}

func (m *Machine) TurnStart(slot, dir int) {
	m.start[slot] = turn(m.start[slot], dir)
	m.encode()
}

// Connect plugs a cable between two letters, and pulls any cable already there
func (m *Machine) Connect(a, b byte) {
	if a == b {
		return
	}
	m.unplug(a)
	m.unplug(b)
	m.plugs[a-'A'], m.plugs[b-'A'] = b, a
	m.encode()
}

func (m *Machine) Disconnect(letter byte) {
	m.unplug(letter)
	m.encode()
}

func (m *Machine) unplug(letter byte) {
	if partner := m.plugs[letter-'A']; partner != 0 {
		m.plugs[letter-'A'], m.plugs[partner-'A'] = 0, 0
	}
}

// Plugs returns the connected pairs in alphabetical order
func (m *Machine) Plugs() (pairs [][2]byte) {
	for k, partner := range m.plugs {
		if letter := enigma.CharacterSet[k]; partner > letter {
			pairs = append(pairs, [2]byte{letter, partner})
		}
	}
	return pairs
}

// Type adds the letters of a text to the message. Lowercase is accepted and
// spaces are ignored. It returns how many letters were added, and how many
// other characters were left out.
func (m *Machine) Type(text string) (added, skipped int) {
	for _, r := range text {
		if r >= 'a' && r <= 'z' {
			r -= 'a' - 'A'
		}
		switch {
		case r == ' ' || r == '\n' || r == '\r' || r == '\t':
		case r < 'A' || r > 'Z' || len(m.input) >= MaxMessage:
			skipped++
		default:
			m.input = append(m.input, byte(r))
			added++
		}
	}
	if added > 0 {
		m.encode()
	}
	return added, skipped
}

// Undo removes the last letter and turns the rotors back
func (m *Machine) Undo() {
	if len(m.input) > 0 {
		m.input = m.input[:len(m.input)-1]
		m.encode()
	}
}

// Clear removes the message and returns the rotors to the start position
func (m *Machine) Clear() {
	m.input = nil
	m.encode()
}

// Lamp returns the lamp for the last letter, or 0 if there is no message
func (m *Machine) Lamp() byte {
	if m.output == "" {
		return 0
	}
	return m.output[len(m.output)-1]
}

func (m *Machine) encode() {
	model := Models[m.model]
	n := len(m.rotors)
	s := enigma.EnigmaSetting{
		Eintrittswalze: enigma.ETW_Enigma1,
		Reflector:      model.Reflectors[m.reflector].Wiring,
	}
	// the engine takes the fastest rotor first
	for k := n - 1; k >= 0; k-- {
		s.Walzenlage = append(s.Walzenlage, m.rotors[k])
		s.Ringstellung = append(s.Ringstellung, m.rings[k])
		s.Rotorstellung = append(s.Rotorstellung, m.start[k])
	}
	for _, p := range m.Plugs() {
		s.Steckerverbindung = append(s.Steckerverbindung, []byte{p[0], p[1]})
	}
	e, err := enigma.NewEnigma(s)
	if err == nil {
		m.output, err = e.Codec(string(m.input))
	}
	if err != nil {
		panic(err) // the methods above only allow valid settings
	}
	m.window = make([]byte, n)
	for k := range m.window {
		m.window[k] = e.Rotors[n-1-k].Position()
	}
}

func turn(letter byte, dir int) byte {
	n := enigma.CharacterSetCount
	return byte('A' + (int(letter-'A')+dir+n)%n)
}

func indexOf(names []string, name string) int {
	for k, v := range names {
		if v == name {
			return k
		}
	}
	return -1
}

// Groups splits a message into lines of five letter groups. If there are more
// lines than fit, it returns the last ones.
func Groups(s string, perLine, maxLines int) (lines []string) {
	const size = 5
	first := 0
	if total := (len(s) + size*perLine - 1) / (size * perLine); total > maxLines {
		first = (total - maxLines) * size * perLine
	}
	for k := first; k < len(s); k += size {
		end := k + size
		if end > len(s) {
			end = len(s)
		}
		if (k/size)%perLine == 0 {
			lines = append(lines, s[k:end])
		} else {
			lines[len(lines)-1] += " " + s[k:end]
		}
	}
	return lines
}
