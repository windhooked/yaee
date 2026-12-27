package enigma_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/windhooked/yaee/src/enigma"
)

func validSetting() enigma.EnigmaSetting {
	return enigma.EnigmaSetting{
		Walzenlage:     []string{"III", "II", "I"},
		Ringstellung:   []byte("AAA"),
		Eintrittswalze: enigma.ETW_Enigma1,
		Reflector:      enigma.UKW_B,
		Rotorstellung:  []byte("AAA"),
	}
}

func wantError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("no error, want one containing %q", want)
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("error %q does not contain %q", err, want)
	}
}

func TestNewEnigmaRejectsBadSettings(t *testing.T) {
	tests := []struct {
		name   string
		change func(*enigma.EnigmaSetting)
		want   string
	}{
		{"no rotors", func(m *enigma.EnigmaSetting) { m.Walzenlage = nil }, "0 rotors"},
		{"too many rotors", func(m *enigma.EnigmaSetting) { m.Walzenlage = []string{"I", "II", "III", "B", "G"} }, "5 rotors"},
		{"unknown rotor", func(m *enigma.EnigmaSetting) { m.Walzenlage[1] = "X" }, `unknown rotor "X"`},
		{"greek wheel first", func(m *enigma.EnigmaSetting) { m.Walzenlage = []string{"B", "V", "VI", "VIII"} }, `rotor "B" in place 1`},
		{"no greek wheel in place 4", func(m *enigma.EnigmaSetting) { m.Walzenlage = []string{"I", "II", "III", "IV"} }, `rotor "IV" in place 4`},
		{"short ring setting", func(m *enigma.EnigmaSetting) { m.Ringstellung = []byte("AA") }, "Ringstellung has 2 letters for 3 rotors"},
		{"lowercase ring setting", func(m *enigma.EnigmaSetting) { m.Ringstellung = []byte("AaA") }, "Ringstellung: 'a' at position 2"},
		{"long start position", func(m *enigma.EnigmaSetting) { m.Rotorstellung = []byte("AAAA") }, "Rotorstellung has 4 letters for 3 rotors"},
		{"start position not a letter", func(m *enigma.EnigmaSetting) { m.Rotorstellung = []byte{'A', 'A', 255} }, "Rotorstellung"},
		{"missing entry wheel", func(m *enigma.EnigmaSetting) { m.Eintrittswalze = "" }, "Eintrittswalze has 0 letters"},
		{"entry wheel repeats a letter", func(m *enigma.EnigmaSetting) { m.Eintrittswalze = "AACDEFGHIJKLMNOPQRSTUVWXYZ" }, "Eintrittswalze uses A twice"},
		{"reflector name instead of wiring", func(m *enigma.EnigmaSetting) { m.Reflector = "B" }, "Reflector has 1 letters"},
		{"reflector not a letter", func(m *enigma.EnigmaSetting) { m.Reflector = strings.ToLower(enigma.UKW_B) }, "Reflector: 'y' at position 1"},
		{"reflector maps to itself", func(m *enigma.EnigmaSetting) { m.Reflector = enigma.CharacterSet }, "does not pair A"},
		{"reflector not in pairs", func(m *enigma.EnigmaSetting) { m.Reflector = enigma.W_I.Code }, "does not pair A"},
		{"bad plug", func(m *enigma.EnigmaSetting) { m.Steckerverbindung = [][]byte{{'A'}} }, "want 2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := validSetting()
			tt.change(&m)
			h, err := enigma.NewEnigma(m)
			wantError(t, err, tt.want)
			if h != nil {
				t.Fatal("got a machine along with the error")
			}
		})
	}
}

func TestNewEnigmaAcceptsAllReflectors(t *testing.T) {
	for _, r := range []string{enigma.UKW_A, enigma.UKW_B, enigma.UKW_C, enigma.UKW_Bruno, enigma.UKW_Casar} {
		m := validSetting()
		m.Reflector = r
		newEnigma(t, m)
	}
}

func TestNewPlugboardRejectsBadPlugs(t *testing.T) {
	tests := []struct {
		name string
		pb   [][]byte
		want string
	}{
		{"three letters", [][]byte{{'A', 'B', 'C'}}, "connects 3 letters"},
		{"lowercase", [][]byte{{'A', 'b'}}, "not a letter A-Z"},
		{"number 0", [][]byte{{0, 1}}, "not a letter A-Z"},
		{"number 27", [][]byte{{1, 27}}, "not a letter A-Z"},
		{"plugged to itself", [][]byte{{'A', 'A'}}, "A to itself"},
		{"plugged twice", [][]byte{{'A', 'E'}, {'E', 'F'}}, "E is plugged twice"},
		{"plugged twice as letter and number", [][]byte{{'A', 'E'}, {6, 1}}, "A is plugged twice"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := enigma.NewPlugboard(tt.pb)
			wantError(t, err, tt.want)
		})
	}
}

func TestNewPlugboard(t *testing.T) {
	letters := [][]byte{{'A', 'E'}, {'Z', 'L'}}
	for _, pb := range [][][]byte{letters, {{1, 5}, {26, 12}}} {
		h, err := enigma.NewPlugboard(pb)
		if err != nil {
			t.Fatal(err)
		}
		for in, want := range map[byte]byte{'A': 'E', 'E': 'A', 'Z': 'L', 'L': 'Z', 'B': 'B'} {
			if got := h.Encode(in-'A') + 'A'; got != want {
				t.Fatalf("plugs %v: %c -> %c, want %c", pb, in, got, want)
			}
		}
	}
	if !reflect.DeepEqual(letters, [][]byte{{'A', 'E'}, {'Z', 'L'}}) {
		t.Fatalf("the caller's setting was changed to %v", letters)
	}
	if _, err := enigma.NewPlugboard(enigma.PB_30); err != nil {
		t.Fatal(err)
	}
}

func TestCodecRejectsBadMessages(t *testing.T) {
	h := newEnigma(t, validSetting())
	for message, want := range map[string]string{
		"HELLO WORLD": "' ' at position 6",
		"Hello":       "'e' at position 2",
		"AB1":         "'1' at position 3",
		"\xff":        "at position 1",
	} {
		out, err := h.Codec(message)
		wantError(t, err, want)
		if out != "" {
			t.Fatalf("got output %q along with the error", out)
		}
	}
	if _, err := h.Step('a'); err == nil {
		t.Fatal("Step accepted a lowercase letter")
	}
	// none of the rejected input may have moved the rotors
	first, err := h.Step('A')
	if err != nil {
		t.Fatal(err)
	}
	if want := codec(t, newEnigma(t, validSetting()), "A"); string(first) != want {
		t.Fatalf("rotors moved: got %c, want %v", first, want)
	}
}
