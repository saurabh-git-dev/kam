package linkpreview

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
)

const (
	maxPicture  = 4 << 20
	maxPixels   = 12_000_000
	shownWidth  = 600
	shownHeight = 600
)

// picture reads the image a page offers for previews and redraws it small. Readers get our copy as a data URL, so
// their browser never contacts the site and never opens the site's file.
func (c *Client) picture(ctx context.Context, page *url.URL, address string) (string, error) {
	link, err := page.Parse(address)
	if err != nil || address == "" || len(address) > maxURL || !openable(link) {
		return "", ErrNotOpened
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, link.String(), nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept", "image/jpeg,image/png,image/gif")
	response, err := c.http.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, maxPicture+1))
	if err != nil || response.StatusCode != http.StatusOK || len(data) > maxPicture {
		return "", errors.New("no usable picture")
	}
	// The size comes first: a tiny file can claim to be enormous.
	size, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || size.Width < 100 || size.Height < 50 || size.Width > maxPixels/size.Height {
		return "", errors.New("no usable picture")
	}
	original, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, shrink(original), &jpeg.Options{Quality: 78}); err != nil {
		return "", err
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(out.Bytes()), nil
}

// shrink averages a few points for each new pixel and puts transparent parts on white.
func shrink(from image.Image) image.Image {
	bounds := from.Bounds()
	scale := min(1, float64(shownWidth)/float64(bounds.Dx()), float64(shownHeight)/float64(bounds.Dy()))
	to := image.NewRGBA(image.Rect(0, 0, max(1, int(float64(bounds.Dx())*scale)), max(1, int(float64(bounds.Dy())*scale))))
	const points = 3
	for y := range to.Rect.Dy() {
		for x := range to.Rect.Dx() {
			var r, g, b uint32
			for i := range points * points {
				fromX := bounds.Min.X + (x*points+i%points)*bounds.Dx()/(to.Rect.Dx()*points)
				fromY := bounds.Min.Y + (y*points+i/points)*bounds.Dy()/(to.Rect.Dy()*points)
				red, green, blue, alpha := from.At(fromX, fromY).RGBA()
				white := 0xffff - alpha
				r, g, b = r+(red+white)>>8, g+(green+white)>>8, b+(blue+white)>>8
			}
			to.SetRGBA(x, y, color.RGBA{uint8(r / (points * points)), uint8(g / (points * points)), uint8(b / (points * points)), 255})
		}
	}
	return to
}
