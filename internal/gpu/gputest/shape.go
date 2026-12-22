package gputest

import (
	"math"

	"github.com/egoist/mygo/internal/scene"
)

// WindowsText is what text is corrected with on Windows, at DirectWrite's
// defaults.
func WindowsText() scene.TextParams {
	return scene.TextParams{GammaRatios: scene.GammaRatios(1.8), Contrast: 1, SubpixelContrast: 0.5}
}

// ShapeScene returns a scene of mask glyphs, discs, marked as package ui
// marks those of paths and icons (scene.Glyph.Shape) if shape, else text's,
// in a frame whose text is corrected with text: dark ones on white and
// light ones on dark, half transparent, of a thin font where text is
// corrected at all, in a gradient, cut by a rounded clip, off the grid, and
// turned. Shapes blend by the area they cover, so it draws the same pixels
// whatever text is; text does not.
func ShapeScene(text scene.TextParams, shape bool) *scene.Scene {
	atlas := scene.NewAtlas(1, 64, 64)
	disc := make([]byte, 16*16)
	for y := range 16 {
		for x := range 16 {
			dx, dy := float64(x)-7.5, float64(y)-7.5
			disc[y*16+x] = byte(255 * clamp(7.5-math.Sqrt(dx*dx+dy*dy)))
		}
	}
	u, v, _ := atlas.Alloc(16, 16)
	atlas.Put(u, v, 16, 16, disc, 16)
	white, ink := scene.Color{R: 249, G: 249, B: 249, A: 255}, scene.Color{R: 20, G: 24, B: 32, A: 255}
	blue, red := scene.Color{R: 32, G: 96, B: 192, A: 255}, scene.Color{R: 220, G: 40, B: 40, A: 255}
	s := &scene.Scene{Width: 200, Height: 120, Clear: scene.Color{R: 255, G: 255, B: 255, A: 255}, MaskAtlas: atlas, Text: text}
	s.Ops = append(s.Ops, scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: 100, W: 100, H: 120}, Color: scene.Color{R: 32, G: 32, B: 32, A: 255}})
	run := func(op scene.Op, y float32, m scene.Affine, colors ...scene.Color) {
		op.Kind, op.Start = scene.OpGlyphs, int32(len(s.Glyphs))
		for _, x := range []float32{0, 100} {
			for i, c := range colors {
				s.Glyphs = append(s.Glyphs, scene.Glyph{Transform: m, X: x + 6 + float32(i*18), Y: y, W: 16, H: 16,
					U: uint16(u), V: uint16(v), UW: 16, VH: 16, Color: c, Thin: i == 4 && text != scene.TextParams{}, Shape: shape})
			}
		}
		op.End = int32(len(s.Glyphs))
		s.Ops = append(s.Ops, op)
	}
	half := blue
	half.A = 128
	colors := []scene.Color{ink, white, blue, half, ink}
	run(scene.Op{}, 4, scene.Affine{}, colors...)
	run(scene.Op{Paint: scene.PaintLinear, Color: red, Color2: white, Gradient: [4]float32{0, 0, 200, 0}}, 24, scene.Affine{}, colors...)
	s.Ops = append(s.Ops, scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 10, Y: 46, W: 180, H: 12}, Radii: [4]float32{6, 6, 6, 6}})
	run(scene.Op{}, 44, scene.Affine{}, colors...)
	s.Ops = append(s.Ops, scene.Op{Kind: scene.OpPopClip})
	run(scene.Op{Transform: scene.Translation(0.5, 0.25)}, 64, scene.Affine{}, colors...)
	run(scene.Op{Transform: scene.Affine{Set: true, A: 0.995, B: 0.03, C: -0.03, D: 0.995, X: 3, Y: -2}}, 84, scene.Affine{}, colors...)
	run(scene.Op{}, 100, scene.Translation(0.5, 0.5), colors...)
	return s
}
