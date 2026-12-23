package assets

import (
	_ "embed"
	"fmt"
	"image"

	"github.com/loissascha/goi"
)

//go:embed Logo.svg
var logoSVG []byte

var LogoIcon = mustIcon(logoSVG)
var LogoImage = mustImage(logoSVG)

func init() {
	fmt.Println("initializing assets...")
}

func mustIcon(data []byte) *goi.Icon {
	icon, err := goi.NewSVGIcon(data)
	if err != nil {
		panic(err)
	}
	return icon
}

func mustImage(data []byte) image.Image {
	i, err := goi.NewSVGImage(data)
	if err != nil {
		panic(err)
	}
	return i
}
