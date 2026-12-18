package platform

import "testing"

func TestFlyoutPlace(t *testing.T) {
	work := Rect{0, 25, 1000, 700} // under a menu bar
	button := Rect{100, 100, 80, 20}
	size := Size{200, 150}
	tests := []struct {
		name   string
		f      Flyout
		anchor Rect
		size   Size
		want   Rect
		fx, fy bool
	}{
		{"below, start", Flyout{Gap: 4}, button, size, Rect{100, 124, 200, 150}, false, false},
		{"below, centered", Flyout{Align: AlignCenter}, button, size, Rect{40, 120, 200, 150}, false, false},
		{"below, end", Flyout{Align: AlignEnd}, Rect{400, 100, 80, 20}, size, Rect{280, 120, 200, 150}, false, false},
		{"flips to the start", Flyout{Align: AlignEnd}, button, size, Rect{100, 120, 200, 150}, true, false},
		{"above", Flyout{Side: SideTop, Gap: 4}, Rect{100, 400, 80, 20}, size, Rect{100, 246, 200, 150}, false, false},
		{"right", Flyout{Side: SideRight, Gap: 2}, button, size, Rect{182, 100, 200, 150}, false, false},
		{"left, end", Flyout{Side: SideLeft, Align: AlignEnd}, Rect{500, 300, 80, 20}, size, Rect{300, 170, 200, 150}, false, false},
		// Not enough room below: above instead, the gap on that side.
		{"flips up", Flyout{Gap: 4}, Rect{100, 600, 80, 20}, size, Rect{100, 446, 200, 150}, false, true},
		// Not enough room right of the start: lines up with the end.
		{"flips to the end", Flyout{}, Rect{900, 100, 80, 20}, size, Rect{780, 120, 200, 150}, true, false},
		// Not enough room on either side: stays, slides back in.
		{"slides", Flyout{}, Rect{100, 300, 80, 20}, Size{200, 600}, Rect{100, 125, 200, 600}, false, false},
		{"slides from the left", Flyout{Side: SideLeft}, Rect{50, 300, 80, 20}, Size{200, 100}, Rect{130, 300, 200, 100}, true, false},
		// Larger than the work area: its start shows, the rest is cut.
		{"shrinks", Flyout{}, button, Size{1200, 900}, Rect{0, 25, 1000, 700}, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, fx, fy := tt.f.Place(tt.anchor, tt.size, work)
			if got != tt.want || fx != tt.fx || fy != tt.fy {
				t.Errorf("Place = %+v, flipped %v %v; want %+v, %v %v", got, fx, fy, tt.want, tt.fx, tt.fy)
			}
		})
	}
}

func TestWorkAreaFor(t *testing.T) {
	displays := []Display{
		{Bounds: Rect{0, 0, 1920, 1080}, WorkArea: Rect{0, 25, 1920, 1055}},
		{Bounds: Rect{1920, -77, 1470, 956}, WorkArea: Rect{1920, -77, 1470, 900}},
	}
	for _, tt := range []struct {
		r    Rect
		want int
	}{
		{Rect{100, 100, 50, 20}, 0},
		{Rect{1900, 100, 50, 20}, 1}, // more of it on the second
		{Rect{1880, 100, 50, 20}, 0},
		{Rect{2000, 100, 0, 0}, 1},   // a point: the nearest display
		{Rect{5000, 100, 10, 10}, 1}, // off every display
		{Rect{-300, 5, 10, 10}, 0},
	} {
		if got := WorkAreaFor(tt.r, displays); got != displays[tt.want].WorkArea {
			t.Errorf("WorkAreaFor(%+v) = %+v, want display %d", tt.r, got, tt.want)
		}
	}
}

// An Exact flyout goes where its app put it: a pixel over an edge of the
// work area moves it by that pixel, where any other flips to the other
// side of its anchor.
func TestFlyoutExactNeverFlips(t *testing.T) {
	work := Rect{X: 0, Y: 0, Width: 3840, Height: 2256}
	size := Size{Width: 696, Height: 948}
	for _, c := range []struct {
		anchor Rect
		x, y   int
	}{
		{Rect{X: 300, Y: 1308}, 300, 1308},                      // fits
		{Rect{X: 300, Y: 1309}, 300, 1308},                      // a pixel below
		{Rect{X: 3145, Y: 100}, 3144, 100},                      // a pixel right
		{Rect{X: -1, Y: -1}, 0, 0},                              // a pixel above and left
		{Rect{X: 300, Y: 1800}, 300, 1308},                      // resized at its old corner
		{Rect{X: 300, Y: 100, Width: 50, Height: 50}, 300, 100}, // the anchor's corner, not its bottom
	} {
		f := Flyout{Anchor: c.anchor, Exact: true, Gap: 9, Side: SideTop}
		r, fx, fy := f.Place(c.anchor, size, work)
		if want := (Rect{X: c.x, Y: c.y, Width: size.Width, Height: size.Height}); r != want || fx || fy {
			t.Errorf("anchor %+v: placed %+v (flipped %v %v), want %+v", c.anchor, r, fx, fy, want)
		}
	}
	f := Flyout{Exact: true}
	left, right := Display{Bounds: Rect{X: -1000, Width: 1000, Height: 1000}, WorkArea: Rect{X: -1000, Width: 1000, Height: 1000}}, Display{Bounds: Rect{Width: 1000, Height: 1000}, WorkArea: Rect{Width: 1000, Height: 1000}}
	if got := WorkAreaFor(f.Probe(Rect{X: -1, Y: 10}, Size{Width: 200, Height: 200}), []Display{left, right}); got != right.WorkArea {
		t.Errorf("a corner a pixel onto the next display goes to %+v", got)
	}
}
