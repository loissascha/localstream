package cache

import (
	"image"
	"testing"

	"github.com/loissascha/goi"
)

func TestPrefetchPriority(t *testing.T) {
	// Manually dequeue jobs to exercise the scheduler without network requests.
	c := NewImageCache(0, goi.Waker{})
	size := image.Pt(144, 216)
	c.putLocked("cached", image.Black, true)
	c.Prefetch([]string{"stale"}, size)
	c.Prefetch([]string{"", "cached", "above", "below", "above", "last"}, size)
	c.GetCachedWebImage("below", size)
	if got := c.nextJob(); got != "below" {
		t.Fatalf("visible request should run first, got %q", got)
	}
	if got := c.nextJob(); got != "above" || c.loading[got].redraw || c.loading[got].size != size {
		t.Fatalf("expected background request for above, got %q", got)
	}
	larger := image.Pt(288, 432)
	c.GetCachedWebImage("above", larger)
	if !c.loading["above"].redraw || c.loading["above"].size != larger || len(c.jobs) != 0 {
		t.Fatal("in-flight prefetch should request a redraw without another download")
	}
	if got := c.nextJob(); got != "last" {
		t.Fatalf("duplicate request: %q", got)
	}
	c.Prefetch([]string{"new"}, size)
	c.Prefetch(nil, image.Point{})
	if len(c.prefetch) != 0 {
		t.Fatal("pending prefetch survived navigation")
	}
}

func TestImageUpgrade(t *testing.T) {
	c := NewImageCache(0, goi.Waker{})
	src := image.NewNRGBA(image.Rect(0, 0, 500, 750))
	small, large := image.Pt(144, 216), image.Pt(288, 432)
	c.Prefetch([]string{"poster"}, small)
	if c.storeImage(c.nextJob(), src) {
		t.Fatal("background load requested redraw")
	}
	preview := c.GetCachedWebImage("poster", small)
	if preview.Bounds().Size() != small || len(c.jobs) != 0 {
		t.Fatal("expected a cached thumbnail")
	}
	if c.GetCachedWebImage("poster", large) != preview || len(c.jobs) != 1 {
		t.Fatal("expected preview during upgrade")
	}
	if !c.storeImage(c.nextJob(), src) {
		t.Fatal("visible upgrade did not request redraw")
	}
	if got := c.GetCachedWebImage("poster", small); got.Bounds().Size() != large || c.order.Len() != 1 {
		t.Fatal("expected one upgraded entry")
	}
	huge := image.Pt(960, 1440)
	c.Prefetch([]string{"poster"}, huge)
	c.storeImage(c.nextJob(), src)
	if c.GetCachedWebImage("poster", huge) != src || len(c.jobs) != 0 {
		t.Fatal("original should never be upscaled or requested again")
	}
}

func TestResizeCover(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 640, 360))
	for i := range src.Pix {
		src.Pix[i] = 255
	}
	dst := resizeCover(src, image.Pt(240, 160))
	if dst.Bounds().Size() != image.Pt(284, 160) || dst.NRGBAAt(0, 0).A != 255 {
		t.Fatalf("unexpected cover image: %v", dst.Bounds())
	}
}
