package raster_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/internal/gpu/gputest"
	"github.com/egoist/mygo/internal/raster"
	"github.com/egoist/mygo/internal/scene"
)

// TestShapesBlendByArea draws mask glyphs that are shapes, as paths and
// icons, in a frame that corrects its text as Windows does: they are the
// pixels of a frame that corrects none, byte for byte, where text's are not.
func TestShapesBlendByArea(t *testing.T) {
	draw := func(text scene.TextParams, shape bool) []byte {
		s := gputest.ShapeScene(text, shape)
		dst := raster.NewImage(s.Width, s.Height)
		raster.Render(dst, s)
		return dst.Pix
	}
	want := draw(scene.TextParams{}, false)
	if got := draw(gputest.WindowsText(), true); !bytes.Equal(got, want) {
		t.Error("shapes are corrected as text is")
	}
	if got := draw(gputest.WindowsText(), false); bytes.Equal(got, want) {
		t.Error("text is not corrected: the scene shows nothing")
	}
}
