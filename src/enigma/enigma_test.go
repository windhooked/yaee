package enigma_test

import (
	"strings"
	"testing"

	"github.com/windhooked/yaee/src/enigma"
)

func newEnigma(t *testing.T, m enigma.EnigmaSetting) *enigma.Enigma {
	t.Helper()
	h, err := enigma.NewEnigma(m)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func codec(t *testing.T, h *enigma.Enigma, message string) string {
	t.Helper()
	out, err := h.Codec(message)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// PASS tag v1
func TestEnigmaAAA123(t *testing.T) {
	//path should be
	// plugboard AA FF
	//ETW AA    FF
	//I BK ,    DG
	//II CD ,   DC
	//III DH ,  HD
	//UKW B ->  DH ^
	//https://piotte13.github.io/enigma-cipher/

	m1 := newEnigma(t, enigma.EnigmaSetting{
		Walzenlage:        []string{"I", "II", "III"},
		Ringstellung:      []byte{'A', 'A', 'A'}, //
		Steckerverbindung: [][]byte{},
		Eintrittswalze:    enigma.ETW_M4,
		Reflector:         enigma.UKW_B,
		Rotorstellung:     []byte{'A', 'A', 'A'},
	})

	code := codec(t, m1, enigma.CharacterSet)
	if "FUVEPUMWARVQKEFGHGDIJFMFXI" == string(code) {
		t.Logf("result FUVEPUMWARVQKEFGHGDIJFMFXI == %v", string(code))
	} else {
		t.Fatalf("cipher text does not match for setting 123 AAA")
	}
}

// PASS tag v1
func TestEnigmaAAA123Plugboard(t *testing.T) {
	//https://piotte13.github.io/enigma-cipher/

	settings := enigma.EnigmaSetting{
		Walzenlage:   []string{"I", "II", "III"},
		Ringstellung: []byte{'A', 'A', 'A'}, //
		Steckerverbindung: [][]byte{
			{'A', 'E'},
			{'Z', 'L'},
		},
		Eintrittswalze: enigma.CharacterSet,
		Reflector:      enigma.UKW_B,
		Rotorstellung:  []byte{'A', 'A', 'A'},
	}

	// encode A-Z
	m10 := newEnigma(t, settings)
	code := codec(t, m10, enigma.CharacterSet)
	// decode
	m11 := newEnigma(t, settings)
	dCode := codec(t, m11, code)

	if "VUVAGUMWERVRKAFGHGDIJFMFXF" == string(code) {
		t.Logf("result VUVAGUMWERVRKAFGHGDIJFMFXF == %v", string(dCode))
	} else {
		t.Fatalf("cipher text does not match for setting 123 AAA with plugboard setting AE,ZL")
	}

}

// https://enigma.hoerenberg.com/index.php?cat=The%20U534%20messages&page=P1030669
// Reflector: C, Greek: B, Wheels: 568, Wheel positions: DGOE, Rings: AAEL, Plugs: AE BF CM DQ HU JN LX PR SZ VW
const test_P1030669 = "VFOFZTNTOQXHMHYSUARPWEDAEEOXNYDZQZHXMFXGMRPCOFERVIVUQNGCSAOVXDZWRUGVADACKFUOOTDXQZBNXDGVXBFPOEVRPBECSYYSIABWAWGCWCFZROYAXSRGVNSLUUIPMTQIKLEZTANXBANMTFKZJNOITINZVCIEGBXADZTMKYPWTTDZXZKDIBZITQRESNHLQIITTPUNKRAZTBSOMIMLLWTLEKVDSFQMFBBECFHEDCAQWIPINCLAUVBSJKCMOXXMJGEPMIOFUEOXPGQUIYOWVPDCNSHW"
const result_P1030669 = "SSDCHEFFUNFXUUUFLOTTXXEINSKKTTTFFFEINSACHTMITZWOSTELLKARTENAUSRUESTUNGSKAGERRAKUNDNORWEGENMITHAFENPLAENENUNDEINSEXEMPLARLFDXBEFXBBBDDDUUUOOOPPPNRXSIEBENVOMZWOVIERXVIERXVIERFUNFXSOFORTNEUSTADTINMARSCHSETZENXZWOKKTTTFFFEINBNEUNVORLPEUFIGKIELBLEIBENXDHEIKKBESTARTEHXNGERBETENXXFXDXUUUAUSBXKF"

// test on https://cryptii.com/pipes/enigma-machine

//https://enigma.hoerenberg.com/index.php?cat=The%20U534%20messages&page=P1030675
// longer message

func TestEnigma_P1030669(t *testing.T) {
	testCipher := strings.ToUpper(strings.ReplaceAll(test_P1030669, " ", ""))

	m4 := newEnigma(t, enigma.EnigmaSetting{
		Walzenlage:   []string{"VIII", "VI", "V", "B"},
		Ringstellung: []byte{'L', 'E', 'A', 'A'}, //
		Steckerverbindung: [][]byte{
			//{'A', 'E'}, {'D', 'Q'}, {'R', 'C'}, {'V', 'B'}, {'M', 'T'}, {'O', 'G'}, {'P', 'F'}, {'Y', 'L'}, {'J', 'W'}, {'I', 'Z'},
			//{'B', 'Q'}, {'C', 'R'}, {'D', 'I'}, {'E', 'J'}, {'K', 'W'}, {'M', 'T'}, {'O', 'S'}, {'P', 'X'}, {'U', 'Z'}, {'G', 'H'},
			//{'A', 'T'}, {'C', 'L'}, {'D', 'H'}, {'E', 'P'}, {'F', 'G'}, {'I', 'O'}, {'J', 'N'}, {'K', 'Q'}, {'M', 'U'}, {'R', 'X'},
			{'A', 'E'}, {'B', 'F'}, {'C', 'M'}, {'D', 'Q'}, {'H', 'U'}, {'J', 'N'}, {'L', 'X'}, {'P', 'R'}, {'S', 'Z'}, {'V', 'W'},
		},
		Eintrittswalze: enigma.ETW_M4,
		Reflector:      enigma.UKW_Casar,
		Rotorstellung:  []byte{'E', 'O', 'G', 'D'},
	})

	code := codec(t, m4, testCipher)
	if code != result_P1030669 {
		t.Fatalf("plain text does not match\n got %v\nwant %v", code, result_P1030669)
	}
}

// the Reichsbahn input wheel is scrambled, so it must be passed in both directions
func TestEnigmaReichsbahnRoundTrip(t *testing.T) {
	settings := enigma.EnigmaSetting{
		Walzenlage:     []string{"I", "II", "III"},
		Ringstellung:   []byte{'C', 'H', 'N'},
		Eintrittswalze: enigma.ETW_Reichsbahn,
		Reflector:      enigma.UKW_B,
		Rotorstellung:  []byte{'X', 'D', 'K'},
	}
	const plain = "HELLOWORLD"

	code := codec(t, newEnigma(t, settings), plain)
	if code == plain {
		t.Fatalf("message was not encoded")
	}
	if got := codec(t, newEnigma(t, settings), code); got != plain {
		t.Fatalf("got %v, want %v", got, plain)
	}
}
