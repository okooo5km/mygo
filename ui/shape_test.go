package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/scene"
)

// TestPathsAndIconsAreShapes checks what blends by the area it covers and
// what as text: the masks of paths, filled, stroked, in a gradient, in
// tiles and drawn on the CPU (pathSpill), and of icons are shapes
// (scene.Glyph.Shape), and the glyphs of text are not.
func TestPathsAndIconsAreShapes(t *testing.T) {
	box := func(w float32) *Path {
		var p Path
		p.MoveTo(4, 4).LineTo(w, 6).LineTo(w-2, 40).LineTo(6, 38).Close()
		return &p
	}
	ink := RGB(20, 24, 32)
	icon := MustParseSVG([]byte(`<svg viewBox="0 0 24 24"><path d="M4 4 L20 6 L12 20 Z"/></svg>`))
	draw := func(fn func(p *Painter, r Rect)) *Tester {
		return coreNewTester(func(c *context) { coreBox(c).Fill().Draw(fn) }, 400, 100)
	}
	for _, c := range []struct {
		name  string
		tt    *Tester
		shape bool
	}{
		{"fill", draw(func(p *Painter, _ Rect) { p.FillPath(box(60), ink) }), true},
		{"stroke", draw(func(p *Painter, _ Rect) { p.StrokePath(box(60), 1.5, ink) }), true},
		{"gradient", draw(func(p *Painter, _ Rect) {
			p.FillPathGradient(box(60), LinearGradient{From: ink, To: RGB(250, 250, 250)})
		}), true},
		{"tiles", draw(func(p *Painter, _ Rect) { p.FillPath(box(6000), ink) }), true},
		{"icon", NewTester(func(c *Context) { Icon(c, icon) }, 100, 100), true},
		{"text", coreNewTester(func(c *context) { coreText(c, "Text") }, 200, 100), false},
	} {
		glyphs := c.tt.rt.scene.Glyphs
		if len(glyphs) == 0 {
			t.Errorf("%s drew no masks", c.name)
		}
		for _, g := range glyphs {
			if g.Shape != c.shape {
				t.Errorf("%s: a mask with Shape %v, want %v", c.name, g.Shape, c.shape)
			}
		}
	}

	defer func(was bool) { spillEveryPath = was }(spillEveryPath)
	spillEveryPath = true
	tt := coreNewTester(func(c *context) {
		coreBox(c).Fill().Background(RGB(255, 255, 255)).Draw(func(p *Painter, _ Rect) {
			// As on Windows, whatever draws the test.
			p.s.Text = scene.TextParams{GammaRatios: scene.GammaRatios(1.8), Contrast: 1}
			p.FillPath(box(60), ink)
		})
	}, 100, 60)
	spilled := tt.Image()
	spillEveryPath = false
	plain := coreNewTester(func(c *context) {
		coreBox(c).Fill().Background(RGB(255, 255, 255)).Draw(func(p *Painter, _ Rect) {
			p.s.Text = scene.TextParams{}
			p.FillPath(box(60), ink)
		})
	}, 100, 60).Image()
	for i := range plain.Pix {
		if d := int(spilled.Pix[i]) - int(plain.Pix[i]); d < -1 || d > 1 {
			t.Fatalf("a path drawn on the CPU is %d levels off its area at byte %d", d, i)
		}
	}
}
