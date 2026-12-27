package ui

import (
	"reflect"
	"strings"
	"testing"
)

func rotors(m *Machine) string {
	var s []string
	for k := 0; k < m.Slots(); k++ {
		s = append(s, m.RotorName(k))
	}
	return strings.Join(s, " ")
}

func window(m *Machine) string {
	var s []byte
	for k := 0; k < m.Slots(); k++ {
		s = append(s, m.Window(k))
	}
	return string(s)
}

func TestTypeAndUndo(t *testing.T) {
	m := NewMachine()
	if m.Lamp() != 0 {
		t.Fatal("a lamp is lit before anything is typed")
	}
	if added, skipped := m.Type("aa a\nA1é!"); added != 4 || skipped != 3 {
		t.Fatalf("added %d, skipped %d, want 4 and 3", added, skipped)
	}
	// I II III from the left at AAA encodes AAAAA to BDZGO
	m.Type("A")
	if m.Input() != "AAAAA" || m.Output() != "BDZGO" || m.Lamp() != 'O' {
		t.Fatalf("%s -> %s, lamp %c", m.Input(), m.Output(), m.Lamp())
	}
	if got := window(m); got != "AAF" {
		t.Fatalf("window = %s, want AAF", got)
	}
	m.Undo()
	if m.Output() != "BDZG" || window(m) != "AAE" {
		t.Fatalf("after undo: %s at %s", m.Output(), window(m))
	}
	m.Clear()
	m.Undo()
	if m.Input() != "" || m.Output() != "" || window(m) != "AAA" {
		t.Fatalf("after clear: %q at %s", m.Output(), window(m))
	}
}

func TestSettingsEncodeTheMessageAgain(t *testing.T) {
	m := NewMachine()
	m.Type("HELLOWORLD")
	plain := m.Output()
	for name, change := range map[string]func(dir int){
		"start":     func(dir int) { m.TurnStart(2, dir) },
		"ring":      func(dir int) { m.TurnRing(2, dir) },
		"rotor":     func(dir int) { m.ChangeRotor(0, dir) },
		"reflector": func(dir int) { m.ChangeReflector(dir) },
		"plug": func(dir int) {
			if dir > 0 {
				m.Connect('H', 'D')
			} else {
				m.Disconnect('D')
			}
		},
	} {
		change(1)
		if m.Output() == plain {
			t.Errorf("%s: output did not change", name)
		}
		change(-1)
		if m.Output() != plain {
			t.Errorf("%s: output did not change back", name)
		}
	}
}

func TestMessageLimit(t *testing.T) {
	m := NewMachine()
	added, skipped := m.Type(strings.Repeat("A", MaxMessage+5))
	if added != MaxMessage || skipped != 5 || len(m.Output()) != MaxMessage {
		t.Fatalf("added %d, skipped %d", added, skipped)
	}
}

func TestChangeRotorSwaps(t *testing.T) {
	m := NewMachine()
	m.ChangeRotor(0, 1)
	if got := rotors(m); got != "II I III" {
		t.Fatalf("got %s, want II I III", got)
	}
	m.ChangeRotor(1, -1) // wraps around to the last rotor
	if got := rotors(m); got != "II V III" {
		t.Fatalf("got %s, want II V III", got)
	}
}

func TestSetModel(t *testing.T) {
	m := NewMachine()
	m.TurnStart(0, 3)
	m.TurnRing(2, -1)
	m.Connect('A', 'B')
	m.Type("ABC")

	m.SetModel(2)
	if got := rotors(m); got != "Beta I II III" {
		t.Fatalf("M4 rotors = %s", got)
	}
	if m.Start(1) != 'D' || m.Ring(3) != 'Z' || m.Partner('B') != 'A' || m.Input() != "ABC" {
		t.Fatal("settings were lost")
	}
	m.ChangeRotor(0, 1)
	if got := rotors(m); got != "Gamma I II III" {
		t.Fatalf("M4 rotors = %s", got)
	}

	for k := 0; k < 3; k++ {
		m.ChangeRotor(1, 1) // I to IV
	}
	m.SetModel(1)
	kept := rotors(m)
	if m.Slots() != 3 || !strings.HasPrefix(kept, "IV ") {
		t.Fatalf("M3 rotors = %s", kept)
	}
	m.ChangeRotor(0, 1)
	m.ChangeRotor(0, 1) // VI does not fit the Enigma I
	m.SetModel(0)
	if got := rotors(m); got != "I II III" {
		t.Fatalf("Enigma I rotors = %s", got)
	}
	if m.ReflectorName() != "B" {
		t.Fatalf("reflector = %s", m.ReflectorName())
	}
}

func TestM4LikeM3(t *testing.T) {
	// with Beta at A, an M4 with the thin B reflector works like an M3 with B
	m := NewMachine()
	m.SetModel(1)
	m.Type("COMPATIBLE")
	want := m.Output()
	m.SetModel(2)
	if m.Output() != want {
		t.Fatalf("M4 %s, M3 %s", m.Output(), want)
	}
}

// every combination that the controls can reach must be valid
func TestEveryChoiceIsValid(t *testing.T) {
	for model := range Models {
		m := NewMachine()
		m.Type("A")
		m.SetModel(model)
		for range Models[model].Reflectors {
			m.ChangeReflector(1)
			for slot := 0; slot < m.Slots(); slot++ {
				for range m.choices(slot) {
					m.ChangeRotor(slot, 1)
				}
			}
		}
	}
}

func TestPlugs(t *testing.T) {
	m := NewMachine()
	m.Connect('E', 'A')
	m.Connect('Z', 'L')
	m.Connect('Q', 'Q')
	if want := [][2]byte{{'A', 'E'}, {'L', 'Z'}}; !reflect.DeepEqual(m.Plugs(), want) {
		t.Fatalf("plugs = %q", m.Plugs())
	}
	m.Connect('A', 'L') // takes both cables out
	if want := [][2]byte{{'A', 'L'}}; !reflect.DeepEqual(m.Plugs(), want) {
		t.Fatalf("plugs = %q", m.Plugs())
	}
	m.Disconnect('L')
	m.Disconnect('L')
	if len(m.Plugs()) != 0 {
		t.Fatalf("plugs = %q", m.Plugs())
	}
}

func TestGroups(t *testing.T) {
	const s = "AAAAABBBBBCCCCCDDDDDEE"
	for _, tt := range []struct {
		lines int
		want  []string
	}{
		{3, []string{"AAAAA BBBBB", "CCCCC DDDDD", "EE"}},
		{2, []string{"CCCCC DDDDD", "EE"}},
	} {
		if got := Groups(s, 2, tt.lines); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%d lines: got %q, want %q", tt.lines, got, tt.want)
		}
	}
	if got := Groups("", 2, 2); len(got) != 0 {
		t.Errorf("empty message: got %q", got)
	}
}
