package app

import (
	"container/list"
	"fmt"
	"image"
	"net/http"
	"sync"
	"time"
)

type imageCacheEntry struct {
	url   string
	image image.Image
}

type imageCache struct {
	mu       sync.Mutex
	cache    map[string]*list.Element
	loading  map[string]bool
	order    *list.List
	capacity int

	jobs chan string
}

func (c *imageCache) runWorker() {
	c.jobs = make(chan string, 20)

	var wg sync.WaitGroup

	for i := range 3 {
		wg.Add(1)
		go c.worker(i, c.jobs, &wg)
	}

	time.Sleep(3 * time.Second)
	for i := range 25 {
		select {
		case c.jobs <- fmt.Sprintf("Job %d", i):
			fmt.Printf("Job %d queued.\n", i)
		default:
			select {
			case oldest := <-c.jobs:
				fmt.Println("dicarded", oldest)
			default:
			}

			c.jobs <- fmt.Sprintf("Job %d", i)
			fmt.Printf("Job %d queued.\n", i)
		}
	}

	close(c.jobs)
	wg.Wait()
}

func (c *imageCache) worker(id int, jobs <-chan string, wg *sync.WaitGroup) {
	for job := range jobs {
		fmt.Println("picked up job:", job)
		time.Sleep(1 * time.Second)
		fmt.Println("finished job:", job)
	}
	wg.Done()
}

func (c *imageCache) Get(url string) (image.Image, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.getLocked(url)
}

func (c *imageCache) getLocked(url string) (image.Image, bool) {
	e, f := c.cache[url]
	if !f {
		return nil, false
	}

	c.order.MoveToFront(e)

	entry := e.Value.(*imageCacheEntry)
	return entry.image, true
}

func (c *imageCache) Put(url string, image image.Image) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.putLocked(url, image)
}

func (c *imageCache) putLocked(url string, image image.Image) {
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

func (a *App) getCachedWebImage(imageUrl string) image.Image {
	if imageUrl == "" {
		return nil
	}

	a.imageCache.mu.Lock()
	defer a.imageCache.mu.Unlock()
	i, found := a.imageCache.getLocked(imageUrl)
	if found {
		return i
	}

	if !a.imageCache.loading[imageUrl] {
		a.imageCache.loading[imageUrl] = true
		go func() {
			i, err := loadImage(imageUrl)

			a.imageCache.mu.Lock()
			defer a.imageCache.mu.Unlock()

			delete(a.imageCache.loading, imageUrl)
			if err != nil {
				fmt.Println("err", err)
				return
			}

			a.imageCache.putLocked(imageUrl, i)
		}()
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
