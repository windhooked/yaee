package enigma_test

import (
	"testing"

	"github.com/windhooked/yaee/src/enigma"
)

// every letter must decode back to itself, and the rotor must report its notch at Q
func TestRotorWheel(t *testing.T) {
	wI := enigma.NewRotorWheel(1, enigma.W_I)
	wI.SetInnerOffset('A')
	wI.SetRingPosition('Z') // step before A //Message Key
	var encoded []byte
	var decoded []byte
	var testChars = []byte(enigma.CharacterSet)
	for _, v := range testChars {
		notch := wI.Step(true) // starts at Z, so the rotor now shows v
		if notch != (v == 'Q') {
			t.Fatalf("at %c: notch = %v", v, notch)
		}
		a := wI.Encode(v - 'A')
		encoded = append(encoded, a+'A')

		z := wI.Decode(a)
		decoded = append(decoded, z+'A')
	}

	if string(decoded) != string(testChars) {
		t.Fatalf("encoded %s, decoded %s, want %s", encoded, decoded, testChars)
	}
}
