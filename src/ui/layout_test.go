package ui

import (
	"fmt"
	"testing"
)

func TestLayout(t *testing.T) {
	for _, screen := range []struct{ w, h float64 }{{1120, 700}, {390, 844}} {
		for slots := 3; slots <= 4; slots++ {
			for tab := range TabNames {
				t.Run(fmt.Sprintf("%vx%v %d rotors tab %d", screen.w, screen.h, slots, tab), func(t *testing.T) {
					checkLayout(t, NewLayout(screen.w, screen.h, slots, tab), slots, tab)
				})
			}
		}
	}
}

func checkLayout(t *testing.T, l *Layout, slots, tab int) {
	count := map[Kind]int{}
	for i, a := range l.Zones {
		count[a.Kind]++
		if a.X < 0 || a.Y < 0 || a.X+a.W > l.W || a.Y+a.H > l.H {
			t.Errorf("zone %+v is outside the page", a)
		}
		if a.W < 28 || a.H < 28 {
			t.Errorf("zone %+v is too small to tap", a)
		}
		if z, ok := l.At(a.Center()); !ok || z != a {
			t.Errorf("the center of zone %+v belongs to %+v", a, z)
		}
		for _, b := range l.Zones[i+1:] {
			const e = 1e-6
			if a.X+e < b.X+b.W && b.X+e < a.X+a.W && a.Y+e < b.Y+b.H && b.Y+e < a.Y+a.H {
				t.Errorf("zones %+v and %+v overlap", a, b)
			}
		}
	}
	keys, plugs := 26, 26
	if l.Narrow {
		keys, plugs = 26*(1-tab), 26*tab
	}
	want := map[Kind]int{KindRotor: 2 * slots, KindStart: 2 * slots, KindRing: 2 * slots, KindKey: keys, KindPlug: plugs}
	for kind, n := range want {
		if count[kind] != n {
			t.Errorf("%d zones of kind %d, want %d", count[kind], kind, n)
		}
	}
	if _, ok := l.At(-1, -1); ok {
		t.Error("found a zone outside the page")
	}
}

func TestFit(t *testing.T) {
	l := NewLayout(2240, 1500, 3, 0)
	if scale, x, y := l.Fit(2240, 1500); scale != 2 || x != 0 || y != 50 {
		t.Fatalf("scale %v, offset %v, %v", scale, x, y)
	}
	if _, ok := l.Lamps.Cell('?'); ok {
		t.Fatal("found a cell for a character that is not a letter")
	}
}
