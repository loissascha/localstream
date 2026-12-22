package assets

import (
	_ "embed"
	"fmt"

	"github.com/loissascha/goi"
)

//go:embed Logo.svg
var logoSVG []byte

var LogoIcon = mustIcon(logoSVG)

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
