package app

import (
	"fmt"
	"image"
	"net/http"
	"sync"
)

type imageCache struct {
	mu    sync.Mutex
	cache map[string]image.Image
}

func (a *App) getCachedWebImage(imageUrl string) image.Image {
	if imageUrl == "" {
		return nil
	}
	a.imageCache.mu.Lock()
	i, found := a.imageCache.cache[imageUrl]
	if found {
		a.imageCache.mu.Unlock()
		return i
	}
	a.imageCache.cache[imageUrl] = nil
	a.imageCache.mu.Unlock()

	go func() {
		i, err := loadImage(imageUrl)

		a.imageCache.mu.Lock()
		defer a.imageCache.mu.Unlock()

		if err != nil {
			fmt.Println("err", err)
			delete(a.imageCache.cache, imageUrl)
			return
		}
		a.imageCache.cache[imageUrl] = i
	}()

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
