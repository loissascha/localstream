package app

import (
	"image"
	"math"

	"github.com/loissascha/goi"
)

// Round physical widths up in steps so small layout changes reuse the cache.
func WebImageSize(width, scale, ratio float32) image.Point {
	const step = 48
	w := int(math.Ceil(float64(width*scale)/step)) * step
	return image.Pt(w, int(math.Ceil(float64(float32(w)/ratio))))
}

func (a *AppContext) DrawWebImage(u *goi.UI, url string, ratio float32) {
	size := WebImageSize(u.AvailableWidth(), u.Scale(), ratio)
	if size.X > 0 {
		u.ImageRatio(a.ImageCache.GetCachedWebImage(url, size), ratio, goi.ImageCover)
	}
}
