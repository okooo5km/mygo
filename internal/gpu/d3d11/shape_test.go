//go:build windows

package d3d11

import (
	"bytes"
	"runtime"
	"testing"

	"github.com/egoist/mygo/internal/gpu/gputest"
	"github.com/egoist/mygo/internal/scene"
)

// TestShapesBlendByArea draws mask glyphs that are shapes, as paths and
// icons, in a frame that corrects its text as Windows does: they are the
// pixels of a frame that corrects none, byte for byte, where text's are
// not, and those of the CPU renderer.
func TestShapesBlendByArea(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	scene.FoldTranslations() // as package ui does
	first := gputest.ShapeScene(scene.TextParams{}, false)
	r, err := New(hiddenWindow(t, first.Width, first.Height))
	if err != nil {
		t.Skip("no Direct3D 11:", err)
	}
	defer r.Release()
	draw := func(text scene.TextParams, shape bool) []byte {
		s := gputest.ShapeScene(text, shape)
		if err := r.draw(s); err != nil {
			t.Fatal(err)
		}
		pix, stride := r.readBack(t)
		gputest.Compare(t, "d3d11-shapes", pix, stride, s)
		return bytes.Clone(pix)
	}
	want := draw(scene.TextParams{}, false)
	if got := draw(gputest.WindowsText(), true); !bytes.Equal(got, want) {
		t.Error("shapes are corrected as text is")
	}
	if got := draw(gputest.WindowsText(), false); bytes.Equal(got, want) {
		t.Error("text is not corrected: the scene shows nothing")
	}
}
