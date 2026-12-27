package enigma

import "testing"

// window returns the visible letters, slowest rotor first as read on the machine
func window(h *Enigma) string {
	var s []byte
	for k := len(h.Rotors) - 1; k >= 0; k-- {
		s = append(s, h.Rotors[k].rotorPosition+'A')
	}
	return string(s)
}

// rotors, rings and start are fastest first, want is as read in the window
func TestStepRotors(t *testing.T) {
	tests := []struct {
		name   string
		rotors []string
		rings  string
		start  string
		want   []string
	}{
		{"double step", []string{"III", "II", "I"}, "AAA", "UDA", []string{"ADV", "AEW", "BFX", "BFY"}},
		{"ring setting does not move the notch", []string{"III", "II", "I"}, "FKT", "UDA", []string{"ADV", "AEW", "BFX", "BFY"}},
		{"notch at Z", []string{"V", "II", "I"}, "AAA", "YAA", []string{"AAZ", "ABA", "ABB"}},
		{"second notch at M", []string{"VIII", "II", "I"}, "AAA", "LAA", []string{"AAM", "ABN", "ABO"}},
		{"greek wheel stays put", []string{"I", "II", "V", "B"}, "AAAA", "QEZA", []string{"AAFR", "AAFS"}},
		{"single rotor", []string{"I"}, "A", "Q", []string{"R", "S"}},
		{"two rotors", []string{"I", "II"}, "AA", "QE", []string{"FR", "FS"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, err := NewEnigma(EnigmaSetting{
				Walzenlage:     tt.rotors,
				Ringstellung:   []byte(tt.rings),
				Eintrittswalze: ETW_Enigma1,
				Reflector:      UKW_B,
				Rotorstellung:  []byte(tt.start),
			})
			if err != nil {
				t.Fatal(err)
			}
			for i, want := range tt.want {
				h.stepRotors()
				if got := window(h); got != want {
					t.Fatalf("after key %d: window = %v, want %v", i+1, got, want)
				}
			}
		})
	}
}
