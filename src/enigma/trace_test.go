package enigma_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/windhooked/yaee/src/enigma"
)

func TestTrace(t *testing.T) {
	var b bytes.Buffer
	enigma.Trace = &b
	defer func() { enigma.Trace = nil }()

	codec(t, newEnigma(t, validSetting()), "A")
	for _, want := range []string{">Plugboard", ">Rotor0", "Reflect", "<Plugboard"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("trace has no %q line:\n%s", want, b.String())
		}
	}
}
