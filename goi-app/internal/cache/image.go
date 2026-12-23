package cache

import (
	"container/list"
	"fmt"
	"image"
	"image/draw"
	"net/http"
	"sync"
)

type imageCacheEntry struct {
	url   string
	image image.Image
}

type ImageCache struct {
	mu       sync.Mutex
	cache    map[string]*list.Element
	loading  map[string]bool
	order    *list.List
	capacity int

	jobs chan string
}

func NewImageCache(workerCount int) *ImageCache {
	imageCache := &ImageCache{
		cache:    map[string]*list.Element{},
		loading:  map[string]bool{},
		order:    list.New(),
		capacity: 100,
		jobs:     make(chan string, 20),
	}
	imageCache.startWorkers(workerCount)
	return imageCache
}

func (c *ImageCache) addJob(url string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.addJobLocked(url)
}

func (c *ImageCache) addJobLocked(url string) {
	c.loading[url] = true
	select {
	case c.jobs <- url:
	default:
		select {
		case oldest := <-c.jobs:
			delete(c.loading, oldest)
		default:
		}
		c.jobs <- url
	}
}

func (c *ImageCache) startWorkers(amount int) {
	for i := range amount {
		go c.worker(i, c.jobs)
	}
}

func (c *ImageCache) worker(id int, jobs <-chan string) {
	fmt.Println("worker", id, "starting to work work")
	for job := range jobs {
		i, err := loadImage(job)

		c.mu.Lock()

		delete(c.loading, job)
		if err == nil {
			convertedImage := toNRGBA(i)
			c.putLocked(job, convertedImage)
		}

		c.mu.Unlock()

		if err != nil {
			fmt.Println("err", err)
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

	if !c.loading[imageUrl] {
		c.addJobLocked(imageUrl)
	}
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

	img, _, err := image.Decode(resp.Body)
	return img, err
}

func toNRGBA(src image.Image) *image.NRGBA {
	if img, ok := src.(*image.NRGBA); ok {
		return img
	}

	bounds := src.Bounds()
	dst := image.NewNRGBA(bounds)

	draw.Draw(dst, bounds, src, bounds.Min, draw.Src)

	return dst
}
