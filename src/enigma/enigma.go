package enigma

import (
	"fmt"
)

type (
	Enigma struct {
		Plugboard   *SB
		StaticWheel *ETW
		Rotors      []*RotorWheel
		Reflector   *UKW
	}
	EnigmaSetting struct {
		//Rotor placement I II III etc., fastest (rightmost) rotor first
		//Ringstellung and Rotorstellung use the same order
		Walzenlage []string
		// Ring setting, offset of the wiring inside the rotor
		Ringstellung []byte
		//Plugboard, Steckerverbindung
		Steckerverbindung [][]byte
		//StaticWheel ETW, usually 1-1
		Eintrittswalze string
		//Reflector UKW A, B, C
		Reflector string
		// Start position, the letter visible in the window
		Rotorstellung []byte
	}
)

const (
	numChars = 26
)

/*
keyboard - plugboard - static wheel - w0, w1, w2 - reflector
*/

// NewEnigma builds a machine, or returns an error if the setting is not usable
func NewEnigma(m EnigmaSetting) (*Enigma, error) {
	if err := m.validate(); err != nil {
		return nil, err
	}

	h := new(Enigma)

	//Wire plugboard
	pb, err := NewPlugboard(m.Steckerverbindung)
	if err != nil {
		return nil, err
	}
	h.Plugboard = pb

	// insert static input wheel, scambled on some machines
	h.StaticWheel = &ETW{W: NewWheel(m.Eintrittswalze)}

	//inser reflector
	h.Reflector = &UKW{W: NewWheel(m.Reflector)}

	//insert rotors
	for k, v := range m.Walzenlage {
		switch v {
		case "I":
			h.Rotors = append(h.Rotors, NewRotorWheel(k, W_I))
		case "II":
			h.Rotors = append(h.Rotors, NewRotorWheel(k, W_II))
		case "III":
			h.Rotors = append(h.Rotors, NewRotorWheel(k, W_III))
		case "IV":
			h.Rotors = append(h.Rotors, NewRotorWheel(k, W_IV))
		case "V":
			h.Rotors = append(h.Rotors, NewRotorWheel(k, W_V))
		case "VI":
			h.Rotors = append(h.Rotors, NewRotorWheel(k, W_VI))
		case "VII":
			h.Rotors = append(h.Rotors, NewRotorWheel(k, W_VII))
		case "VIII":
			h.Rotors = append(h.Rotors, NewRotorWheel(k, W_VIII))
		case "B":
			h.Rotors = append(h.Rotors, NewRotorWheel(k, W_Beta))
		case "G":
			h.Rotors = append(h.Rotors, NewRotorWheel(k, W_Gamma))
		default:
			return nil, fmt.Errorf("enigma: unknown rotor %q", v)
		}
		h.Rotors[k].SetInnerOffset(m.Ringstellung[k])   // inner rotor offset
		h.Rotors[k].SetRingPosition(m.Rotorstellung[k]) // position visible from outside
	}
	return h, nil

}

// Codec encodes or decodes a message of letters A-Z. The message is checked
// first, so the rotors do not move if it returns an error.
func (h *Enigma) Codec(message string) (string, error) {
	if err := validateMessage(message); err != nil {
		return "", err
	}
	var o []byte
	for _, v := range []byte(message) {
		c := h.step(v)
		o = append(o, c)
	}
	return string(o), nil
}

// stepRotors moves the rotors for one key press, before the letter is encoded.
// The first rotor always moves. A rotor at its notch moves its left neighbour,
// and the middle rotor then moves along with it (the double step). Only the
// first three rotors move: the fourth, the M4 Greek wheel, has no pawl.
func (h *Enigma) stepRotors() {
	n := len(h.Rotors)
	if n == 0 {
		return
	}
	// read both notches before anything moves
	first := h.Rotors[0].AtNotch()
	middle := n > 2 && h.Rotors[1].AtNotch()

	h.Rotors[0].Step(true)
	if n > 1 {
		h.Rotors[1].Step(first || middle)
	}
	if n > 2 {
		h.Rotors[2].Step(middle)
	}
}

// Step presses one key, a letter A-Z, and returns the lamp that lights up
func (h *Enigma) Step(i byte) (o byte, err error) {
	if !isLetter(i) {
		return 0, fmt.Errorf("enigma: key %q is not a letter A-Z", i)
	}
	return h.step(i), nil
}

func (h *Enigma) step(i byte) (o byte) {
	index := i - 'A' // index of char

	//plugboard ->
	index = h.Plugboard.Encode(index)

	//Input Rotor -> the setting lists the key wired to each contact, so going
	//from key to contact is the reverse lookup
	index = h.StaticWheel.Decode(index)

	// Main Rotors ->
	h.stepRotors()

	for k := range h.Rotors {
		index = h.Rotors[k].Encode(index)
	}

	// Reflector ->
	out := h.Reflector.Encode(index)
	fmt.Printf("Reflect in=%2v:%v out=%2v:%v\n", index, string(index+'A'), out, string(out+'A'))
	index = out

	// Decode back, through Rotors <-
	for k := range h.Rotors {
		k = len(h.Rotors) - 1 - k
		// start from the end
		index = h.Rotors[k].Decode(index)
	}

	//Input Rotor <-
	index = h.StaticWheel.Encode(index)

	//plugboard <-
	index = h.Plugboard.Decode(index)
	o = index + 'A'

	return
}
