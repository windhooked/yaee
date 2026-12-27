package enigma

import "fmt"

const (
	maxRotors  = 4
	greekIndex = 3 // the Greek wheel sits left of the three moving rotors
)

func isLetter(c byte) bool {
	return c >= 'A' && c <= 'Z'
}

// validate checks everything except the plugboard, which NewPlugboard checks
func (m EnigmaSetting) validate() error {
	n := len(m.Walzenlage)
	if n < 1 || n > maxRotors {
		return fmt.Errorf("enigma: %d rotors, want 1 to %d", n, maxRotors)
	}
	for k, name := range m.Walzenlage {
		// this also catches rotors listed left to right instead of fastest first
		if greek := name == W_Beta.Name || name == W_Gamma.Name; greek != (k == greekIndex) {
			return fmt.Errorf("enigma: rotor %q in place %d: the Greek wheels B and G go in place %d, and only there (list the fastest rotor first)", name, k+1, greekIndex+1)
		}
	}
	if err := validateLetters("Ringstellung", m.Ringstellung, n); err != nil {
		return err
	}
	if err := validateLetters("Rotorstellung", m.Rotorstellung, n); err != nil {
		return err
	}
	if err := validateWiring("Eintrittswalze", m.Eintrittswalze); err != nil {
		return err
	}
	if err := validateWiring("Reflector", m.Reflector); err != nil {
		return err
	}
	// a reflector connects its contacts in pairs
	for k := range m.Reflector {
		v := m.Reflector[k]
		if back := m.Reflector[v-'A']; v == CharacterSet[k] || back != CharacterSet[k] {
			return fmt.Errorf("enigma: Reflector does not pair %c with another letter", CharacterSet[k])
		}
	}
	return nil
}

// validateLetters checks for one letter A-Z per rotor
func validateLetters(name string, s []byte, rotors int) error {
	if len(s) != rotors {
		return fmt.Errorf("enigma: %s has %d letters for %d rotors", name, len(s), rotors)
	}
	for k, v := range s {
		if !isLetter(v) {
			return fmt.Errorf("enigma: %s: %q at position %d is not a letter A-Z", name, v, k+1)
		}
	}
	return nil
}

// validateWiring checks that every letter A-Z occurs exactly once
func validateWiring(name, s string) error {
	if len(s) != CharacterSetCount {
		return fmt.Errorf("enigma: %s has %d letters, want %d", name, len(s), CharacterSetCount)
	}
	var seen [CharacterSetCount]bool
	for k := 0; k < len(s); k++ {
		v := s[k]
		if !isLetter(v) {
			return fmt.Errorf("enigma: %s: %q at position %d is not a letter A-Z", name, v, k+1)
		}
		if seen[v-'A'] {
			return fmt.Errorf("enigma: %s uses %c twice", name, v)
		}
		seen[v-'A'] = true
	}
	return nil
}

func validateMessage(message string) error {
	for k := 0; k < len(message); k++ {
		if !isLetter(message[k]) {
			return fmt.Errorf("enigma: message: %q at position %d is not a letter A-Z", message[k], k+1)
		}
	}
	return nil
}
