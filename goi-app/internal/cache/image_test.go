package cache

import (
	"image"
	"testing"

	"github.com/loissascha/goi"
)

func TestPrefetchPriority(t *testing.T) {
	// Manually dequeue jobs to exercise the scheduler without network requests.
	c := NewImageCache(0, goi.Waker{})
	c.put("cached", image.Black)
	c.Prefetch([]string{"stale"})
	c.Prefetch([]string{"", "cached", "above", "below", "above", "last"})
	c.GetCachedWebImage("below")
	if got := c.nextJob(); got != "below" {
		t.Fatalf("visible request should run first, got %q", got)
	}
	if got := c.nextJob(); got != "above" || c.loading[got] {
		t.Fatalf("expected background request for above, got %q", got)
	}
	c.GetCachedWebImage("above")
	if !c.loading["above"] || len(c.jobs) != 0 {
		t.Fatal("in-flight prefetch should request a redraw without another download")
	}
	if got := c.nextJob(); got != "last" {
		t.Fatalf("duplicate request: %q", got)
	}
	c.Prefetch([]string{"new"})
	c.Prefetch(nil)
	if len(c.prefetch) != 0 {
		t.Fatal("pending prefetch survived navigation")
	}
}
