package settings

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"

	"kam/internal/platform/imaging"
)

// LogoLimit is the largest logo file Root may upload.
const LogoLimit = 2 << 20

// The logo's longer side, in pixels: at least the size of the smaller icons, and at most what is worth decoding.
const (
	logoSmallest = 192
	logoLargest  = 4096
)

var errLogo = errors.New("the logo is not a PNG or JPEG picture of the right size")

// icon is one address the web app serves its icon at, which the workspace's logo takes over. The product's own file of
// that name is in ui/public.
type icon struct {
	name string
	// operation names its route in the API's document.
	operation string
	// An ICO file holds every size; a PNG has one.
	sizes []int
	// share is how much of the square the logo takes up; the rest is filled when fill is set.
	share float64
	fill  bool
}

// icons are every address that shows the product's icon: the tab, the page that installs the app, Apple's home screen,
// and AppMark in the web app, which shows icon-192.png.
var icons = []icon{
	{name: "icon-512.png", operation: "largeIcon", sizes: []int{512}, share: 1},
	{name: "icon-192.png", operation: "smallIcon", sizes: []int{192}, share: 1},
	// Android cuts a maskable icon to a circle or other shape: the logo stays in the middle, which every shape keeps.
	{name: "icon-maskable-512.png", operation: "maskableIcon", sizes: []int{512}, share: 0.6, fill: true},
	// Apple puts a transparent icon on black, and rounds its corners.
	{name: "apple-touch-icon.png", operation: "appleTouchIcon", sizes: []int{180}, share: 0.8, fill: true},
	{name: "favicon.ico", operation: "faviconIco", sizes: []int{32, 48}, share: 1},
}

func (i icon) contentType() string {
	if len(i.sizes) > 1 {
		return "image/x-icon"
	}
	return "image/png"
}

type madeIcon struct {
	name, contentType string
	image             []byte
}

// makeIcons reads the uploaded logo and makes the picture of every icon address from it.
func makeIcons(data []byte) ([]madeIcon, error) {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || max(config.Width, config.Height) < logoSmallest || max(config.Width, config.Height) > logoLargest {
		return nil, errLogo
	}
	logo, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errLogo
	}
	background := backgroundOf(logo)
	made := make([]madeIcon, 0, len(icons))
	for _, i := range icons {
		fill := color.Color(color.Transparent)
		if i.fill {
			fill = background
		}
		squares := make([]image.Image, len(i.sizes))
		for n, size := range i.sizes {
			squares[n] = imaging.Square(logo, size, i.share, fill)
		}
		var picture []byte
		if len(squares) > 1 {
			picture, err = imaging.ICO(squares...)
		} else {
			picture, err = imaging.PNG(squares[0])
		}
		if err != nil {
			return nil, err
		}
		made = append(made, madeIcon{name: i.name, contentType: i.contentType(), image: picture})
	}
	return made, nil
}

// backgroundOf is what fills the icons that may not be transparent: the logo's own corner when that is solid, so the
// logo seems to go on to the edge, and white otherwise.
func backgroundOf(logo image.Image) color.Color {
	corner := color.NRGBAModel.Convert(logo.At(logo.Bounds().Min.X, logo.Bounds().Min.Y)).(color.NRGBA)
	if corner.A == 0xff {
		return corner
	}
	return color.White
}
