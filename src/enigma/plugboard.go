package enigma

import "fmt"

/*
https://de.wikipedia.org/wiki/Enigma-M4

----------------------------------------------------------------------
| Mo-  |                                                    | Grund- |
| nats-|      S t e c k e r v e r b i n d u n g e n         | stel-  |
| tag  |                                                    | lung   |
----------------------------------------------------------------------
|  30. |18/26 17/4 21/6 3/16 19/14 22/7 8/1 12/25 5/9 10/15 |H F K D |
|  29. |20/13 2/3 10/4 21/24 12/1 6/5 16/18 15/8 7/11 23/26 |O M S R |
|  28. |9/14 4/5 18/24 3/16 20/26 23/21 12/19 13/2 22/6 1/8 |E Y D X |
|  27. |16/2 25/21 6/20 9/17 22/1 15/4 18/26 8/23 3/14 5/19 |T C X K |
|  26. |20/13 26/11 3/4 7/24 14/9 16/10 8/17 12/5 2/6 15/23 |Y S R B |
*/
var (

	//|  30. |18/26 17/4 21/6 3/16 19/14 22/7 8/1 12/25 5/9 10/15 |H F K D |
	PB_30 = [][]byte{{18, 26}, {17, 4}, {21, 6}, {3, 16}, {19, 14}, {22, 7}, {8, 1}, {12, 25}, {5, 9}, {10, 15}}
)

type (
	//Steckerbrett
	SB struct {
		Setting [][]byte
		lut     [len(CharacterSet) + 2]uint8 // lookup table
	}
)

// NewPlugboard wires up pairs of letters A-Z, or of numbers 1-26 as on the key
// sheets. The setting is not modified.
func NewPlugboard(pb [][]byte) (*SB, error) {
	h := new(SB)
	h.Setting = pb
	if err := h.WireUp(); err != nil {
		return nil, err
	}
	return h, nil
}

// index 0 is reserved for unplugged, 1-26
func (h *SB) WireUp() error {
	var lut [len(h.lut)]uint8
	for _, v := range h.Setting {
		if len(v) != 2 {
			return fmt.Errorf("enigma: plug %v connects %d letters, want 2", v, len(v))
		}
		var pair [2]uint8
		for k, c := range v {
			switch {
			case isLetter(c):
				pair[k] = c - 'A' + 1
			case c >= 1 && int(c) <= CharacterSetCount:
				pair[k] = c
			default:
				return fmt.Errorf("enigma: plug %v: %d is not a letter A-Z or a number 1-%d", v, c, CharacterSetCount)
			}
		}
		if pair[0] == pair[1] {
			return fmt.Errorf("enigma: plug connects %c to itself", pair[0]-1+'A')
		}
		for _, c := range pair {
			if lut[c] != 0 {
				return fmt.Errorf("enigma: %c is plugged twice", c-1+'A')
			}
		}
		lut[pair[0]] = pair[1]
		lut[pair[1]] = pair[0]
	}
	h.lut = lut
	return nil
}

// Encode on the plugboard reroutes if plug wires are inserted, else input bridges to output
func (h *SB) Encode(n uint8) (out uint8) {
	out = h.lut[n+1]
	if out == 0 { // unplugged is dtraight out
		out = n
	} else {
		out--
	}
	fmt.Printf(">Plugboard in=%2v:%v out=%2v:%v\n", n, string(n+'A'), out, string(out+'A'))
	return
}
func (h *SB) Decode(n uint8) (out uint8) {
	out = h.lut[n+1]
	if out == 0 { // unplugged is dtraight out
		out = n
	} else {
		out--
	}
	fmt.Printf("<Plugboard in=%2v:%v out=%2v:%v\n", n, string(n+'A'), out, string(out+'A'))
	return
}
