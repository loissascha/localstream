package cache

import (
	"container/list"
	"fmt"
	"image"
	"math"
	"net/http"
	"sync"

	"github.com/loissascha/goi"
	"golang.org/x/image/draw"
)

type imageCacheEntry struct {
	url      string
	image    image.Image
	original bool
}

func (e *imageCacheEntry) covers(size image.Point) bool {
	b := e.image.Bounds()
	return e.original || (b.Dx() >= size.X && b.Dy() >= size.Y)
}

type imageRequest struct {
	size   image.Point
	redraw bool
}

type ImageCache struct {
	mu       sync.Mutex
	cache    map[string]*list.Element
	loading  map[string]imageRequest
	order    *list.List
	capacity int

	ready        *sync.Cond
	jobs         []string
	prefetch     []string
	prefetchSize image.Point
	waker        goi.Waker
}

func NewImageCache(workerCount int, waker goi.Waker) *ImageCache {
	imageCache := &ImageCache{
		cache:    map[string]*list.Element{},
		loading:  map[string]imageRequest{},
		order:    list.New(),
		capacity: 100,
		waker:    waker,
	}
	imageCache.ready = sync.NewCond(&imageCache.mu)
	for range workerCount {
		go imageCache.worker()
	}
	return imageCache
}

// Prefetch replaces pending background work with the current neighboring rows.
// Only claim a URL when a worker takes it, so visible requests can jump ahead.
func (c *ImageCache) Prefetch(urls []string, size image.Point) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.prefetch = c.prefetch[:0]
	c.prefetchSize = size
	for _, url := range urls {
		if _, busy := c.loading[url]; url != "" && !busy && !c.coversLocked(url, size) {
			c.prefetch = append(c.prefetch, url)
		}
	}
	if len(c.prefetch) > 0 {
		c.ready.Broadcast()
	}
}

func (c *ImageCache) nextJob() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	for {
		if len(c.jobs) > 0 {
			url := c.jobs[0]
			c.jobs = c.jobs[1:]
			return url
		}
		for len(c.prefetch) > 0 {
			url := c.prefetch[0]
			c.prefetch = c.prefetch[1:]
			if _, busy := c.loading[url]; busy || c.coversLocked(url, c.prefetchSize) {
				continue
			}
			c.loading[url] = imageRequest{size: c.prefetchSize}
			return url
		}
		c.ready.Wait()
	}
}

func (c *ImageCache) worker() {
	for {
		job := c.nextJob()
		src, err := loadImage(job)
		if err != nil {
			c.mu.Lock()
			delete(c.loading, job)
			c.mu.Unlock()
			fmt.Println("err", err)
			continue
		}
		if c.storeImage(job, src) {
			c.waker.RequestRedraw()
		}
	}
}

// An upgrade may arrive during download or scaling. Reuse the decoded
// original and keep the expensive scaling work outside the cache lock.
func (c *ImageCache) storeImage(url string, src *image.NRGBA) bool {
	c.mu.Lock()
	for {
		size := c.loading[url].size
		c.mu.Unlock()
		img := resizeCover(src, size)
		c.mu.Lock()
		req := c.loading[url]
		if size != req.size && img != src {
			continue
		}
		delete(c.loading, url)
		c.putLocked(url, img, img == src)
		c.mu.Unlock()
		return req.redraw
	}
}

func resizeCover(src *image.NRGBA, size image.Point) *image.NRGBA {
	b := src.Bounds()
	if size.X >= b.Dx() || size.Y >= b.Dy() || size.X <= 0 || size.Y <= 0 {
		return src
	}
	// Preserve enough pixels in both dimensions for ImageCover to crop.
	scale := max(float64(size.X)/float64(b.Dx()), float64(size.Y)/float64(b.Dy()))
	w := int(math.Round(float64(b.Dx()) * scale))
	h := int(math.Round(float64(b.Dy()) * scale))
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	if src.Opaque() {
		// Opaque RGBA and NRGBA pixels are identical. Use the optimized RGBA scaler.
		in := &image.RGBA{Pix: src.Pix, Stride: src.Stride, Rect: b}
		out := &image.RGBA{Pix: dst.Pix, Stride: dst.Stride, Rect: dst.Bounds()}
		draw.ApproxBiLinear.Scale(out, out.Bounds(), in, b, draw.Src, nil)
	} else {
		draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	}
	return dst
}

func (c *ImageCache) coversLocked(url string, size image.Point) bool {
	e := c.cache[url]
	return e != nil && e.Value.(*imageCacheEntry).covers(size)
}

func (c *ImageCache) putLocked(url string, image image.Image, original bool) {
	e, f := c.cache[url]
	if f {
		entry := e.Value.(*imageCacheEntry)
		entry.image = image
		entry.original = original
		c.order.MoveToFront(e)
		return
	}

	entry := &imageCacheEntry{
		url:      url,
		image:    image,
		original: original,
	}

	l := c.order.PushFront(entry)
	c.cache[url] = l

	if c.order.Len() > c.capacity {
		oldest := c.order.Back()
		entry := oldest.Value.(*imageCacheEntry)

		delete(c.cache, entry.url)
		c.order.Remove(oldest)
	}
}

func (c *ImageCache) GetCachedWebImage(imageUrl string, size image.Point) image.Image {
	if imageUrl == "" {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	var current image.Image
	if e := c.cache[imageUrl]; e != nil {
		c.order.MoveToFront(e)
		entry := e.Value.(*imageCacheEntry)
		current = entry.image
		if entry.covers(size) {
			return current
		}
	}

	req, busy := c.loading[imageUrl]
	if !busy {
		if len(c.jobs) == 20 {
			delete(c.loading, c.jobs[0])
			c.jobs = c.jobs[1:]
		}
		c.jobs = append(c.jobs, imageUrl)
		c.ready.Signal()
	}
	// A prefetch may already be decoding when this poster becomes visible.
	req.redraw = true
	req.size = image.Pt(max(req.size.X, size.X), max(req.size.Y, size.Y))
	c.loading[imageUrl] = req
	return current
}

func loadImage(url string) (*image.NRGBA, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	return goi.ReadImageNRGBA(resp.Body)
}
