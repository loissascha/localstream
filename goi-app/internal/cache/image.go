package cache

import (
	"container/list"
	"fmt"
	"image"
	"net/http"
	"sync"

	"github.com/loissascha/goi"
)

type imageCacheEntry struct {
	url   string
	image image.Image
}

type ImageCache struct {
	mu       sync.Mutex
	cache    map[string]*list.Element
	loading  map[string]bool // Present while queued or running; true if a redraw is needed.
	order    *list.List
	capacity int

	ready    *sync.Cond
	jobs     []string
	prefetch []string
	waker    goi.Waker
}

func NewImageCache(workerCount int, waker goi.Waker) *ImageCache {
	imageCache := &ImageCache{
		cache:    map[string]*list.Element{},
		loading:  map[string]bool{},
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
func (c *ImageCache) Prefetch(urls []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.prefetch = c.prefetch[:0]
	for _, url := range urls {
		if _, busy := c.loading[url]; url != "" && !busy && c.cache[url] == nil {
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
			if _, busy := c.loading[url]; busy || c.cache[url] != nil {
				continue
			}
			c.loading[url] = false
			return url
		}
		c.ready.Wait()
	}
}

func (c *ImageCache) worker() {
	for {
		job := c.nextJob()
		i, err := loadImage(job)

		c.mu.Lock()
		redraw := c.loading[job]
		delete(c.loading, job)
		if err == nil {
			c.putLocked(job, i)
		}

		c.mu.Unlock()

		if err != nil {
			fmt.Println("err", err)
			continue
		}
		if redraw {
			c.waker.RequestRedraw()
		}
	}
}

func (c *ImageCache) get(url string) (image.Image, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.getLocked(url)
}

func (c *ImageCache) getLocked(url string) (image.Image, bool) {
	e, f := c.cache[url]
	if !f {
		return nil, false
	}

	c.order.MoveToFront(e)

	entry := e.Value.(*imageCacheEntry)
	return entry.image, true
}

func (c *ImageCache) put(url string, image image.Image) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.putLocked(url, image)
}

func (c *ImageCache) putLocked(url string, image image.Image) {
	e, f := c.cache[url]
	if f {
		entry := e.Value.(*imageCacheEntry)
		entry.image = image
		c.order.MoveToFront(e)
		return
	}

	entry := &imageCacheEntry{
		url:   url,
		image: image,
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

func (c *ImageCache) GetCachedWebImage(imageUrl string) image.Image {
	if imageUrl == "" {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	i, found := c.getLocked(imageUrl)
	if found {
		return i
	}

	if _, busy := c.loading[imageUrl]; !busy {
		if len(c.jobs) == 20 {
			delete(c.loading, c.jobs[0])
			c.jobs = c.jobs[1:]
		}
		c.jobs = append(c.jobs, imageUrl)
		c.ready.Signal()
	}
	// A prefetch may already be decoding when this poster becomes visible.
	c.loading[imageUrl] = true
	return nil
}

func loadImage(url string) (image.Image, error) {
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
