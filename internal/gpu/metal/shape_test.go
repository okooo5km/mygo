//go:build darwin

package metal

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/internal/gpu/gputest"
	"github.com/egoist/mygo/internal/scene"
)

// TestShapesBlendByArea draws mask glyphs that are shapes, as paths and
// icons, in a frame that corrects its text as Windows does: they are the
// pixels of a frame that corrects none, byte for byte, where text's are
// not, and those of the CPU renderer.
func TestShapesBlendByArea(t *testing.T) {
	scene.FoldTranslations() // as package ui does
	r, err := newRenderer()
	if err != nil {
		unavailable(t, err)
	}
	defer r.Release()
	draw := func(text scene.TextParams, shape bool) []byte {
		s := gputest.ShapeScene(text, shape)
		pix, err := r.renderOffscreen(s)
		if err != nil {
			t.Fatal(err)
		}
		gputest.Compare(t, "metal-shapes", pix, s.Width*4, s)
		return pix
	}
	want := draw(scene.TextParams{}, false)
	if got := draw(gputest.WindowsText(), true); !bytes.Equal(got, want) {
		t.Error("shapes are corrected as text is")
	}
	if got := draw(gputest.WindowsText(), false); bytes.Equal(got, want) {
		t.Error("text is not corrected: the scene shows nothing")
	}
}
