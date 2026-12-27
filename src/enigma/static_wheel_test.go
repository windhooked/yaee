package enigma_test

import (
	"testing"

	"github.com/windhooked/yaee/src/enigma"
)

func TestStaticWheel(t *testing.T) {
	for _, setting := range []string{enigma.ETW_M4, enigma.ETW_Reichsbahn} {
		wS := &enigma.ETW{W: enigma.NewWheel(setting)}
		// the wheel lists its letters in contact order: 0, 1, 2 ...
		for contact, v := range []byte(setting) {
			index := wS.GetIndex(v)
			if int(index) != contact {
				t.Fatalf("%v: index of %c = %v, want %v", setting, v, index, contact)
			}
			if got := wS.GetChar(index); got != v {
				t.Fatalf("%v: char at %v = %c, want %c", setting, index, got, v)
			}
		}
	}
}
