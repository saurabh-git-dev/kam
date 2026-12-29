// Package imaging makes square icons from a picture, with Go's own image packages: it fits the picture into a square,
// scales it and writes PNG, or an ICO file that holds PNGs.
package imaging

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"math"
)

// Largest is the longer side, in pixels, of a picture worth decoding.
const Largest = 4096

// SquareFile makes a transparent square PNG of size pixels from a PNG or JPEG file whose longer side is at most
// Largest. It draws the picture again, which leaves out all that the file had besides it, such as where a photo was
// taken.
func SquareFile(file []byte, size int) ([]byte, error) {
	config, _, err := image.DecodeConfig(bytes.NewReader(file))
	if err != nil {
		return nil, err
	}
	if min(config.Width, config.Height) < 1 || max(config.Width, config.Height) > Largest {
		return nil, errors.New("the picture is empty or too large")
	}
	picture, _, err := image.Decode(bytes.NewReader(file))
	if err != nil {
		return nil, err
	}
	return PNG(Square(picture, size, 1, color.Transparent))
}

// Square fits picture into a square of size pixels, centred, with the picture's longer side taking up share of it
// (1 fills it). The rest is background, which may be transparent.
func Square(picture image.Image, size int, share float64, background color.Color) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	bg := color.RGBAModel.Convert(background).(color.RGBA)
	for i := 0; i < len(out.Pix); i += 4 {
		out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = bg.R, bg.G, bg.B, bg.A
	}
	bounds := picture.Bounds()
	w, h := float64(bounds.Dx()), float64(bounds.Dy())
	scale := share * float64(size) / math.Max(w, h)
	dw, dh := w*scale, h*scale
	left, top := (float64(size)-dw)/2, (float64(size)-dh)/2
	// Each pixel averages n×n samples of its footprint in the picture, so a picture scaled down keeps its detail and
	// one scaled up stays smooth.
	n := max(1, int(math.Ceil(1/scale)))
	for y := int(math.Floor(top)); y < int(math.Ceil(top+dh)); y++ {
		for x := int(math.Floor(left)); x < int(math.Ceil(left+dw)); x++ {
			var r, g, b, a float64
			for sy := 0; sy < n; sy++ {
				for sx := 0; sx < n; sx++ {
					px := (float64(x) + (float64(sx)+0.5)/float64(n) - left) / scale
					py := (float64(y) + (float64(sy)+0.5)/float64(n) - top) / scale
					if px < 0 || py < 0 || px >= w || py >= h {
						continue
					}
					cr, cg, cb, ca := bilinear(picture, bounds, px, py)
					r, g, b, a = r+cr, g+cg, b+cb, a+ca
				}
			}
			samples := float64(n * n)
			over(out, x, y, r/samples, g/samples, b/samples, a/samples)
		}
	}
	return out
}

// bilinear reads the picture at a point between pixels, premultiplied, each channel from 0 to 1.
func bilinear(picture image.Image, bounds image.Rectangle, x, y float64) (r, g, b, a float64) {
	x, y = x-0.5, y-0.5
	x0, y0 := math.Floor(x), math.Floor(y)
	fx, fy := x-x0, y-y0
	for _, corner := range [4]struct{ dx, dy, weight float64 }{
		{0, 0, (1 - fx) * (1 - fy)}, {1, 0, fx * (1 - fy)}, {0, 1, (1 - fx) * fy}, {1, 1, fx * fy},
	} {
		px := min(max(int(x0+corner.dx), 0), bounds.Dx()-1) + bounds.Min.X
		py := min(max(int(y0+corner.dy), 0), bounds.Dy()-1) + bounds.Min.Y
		cr, cg, cb, ca := picture.At(px, py).RGBA()
		r += corner.weight * float64(cr) / 0xffff
		g += corner.weight * float64(cg) / 0xffff
		b += corner.weight * float64(cb) / 0xffff
		a += corner.weight * float64(ca) / 0xffff
	}
	return r, g, b, a
}

func over(out *image.RGBA, x, y int, r, g, b, a float64) {
	if !(image.Point{x, y}.In(out.Rect)) {
		return
	}
	i := out.PixOffset(x, y)
	keep := 1 - a
	for c, v := range [4]float64{r, g, b, a} {
		out.Pix[i+c] = uint8(math.Round(math.Min(1, v+keep*float64(out.Pix[i+c])/255) * 255))
	}
}

func PNG(picture image.Image) ([]byte, error) {
	var out bytes.Buffer
	err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&out, picture)
	return out.Bytes(), err
}

func ICO(pictures ...image.Image) ([]byte, error) {
	images := make([][]byte, len(pictures))
	for i, picture := range pictures {
		data, err := PNG(picture)
		if err != nil {
			return nil, err
		}
		images[i] = data
	}
	var out bytes.Buffer
	write := func(values ...any) {
		for _, v := range values {
			_ = binary.Write(&out, binary.LittleEndian, v)
		}
	}
	write(uint16(0), uint16(1), uint16(len(images)))
	offset := 6 + 16*len(images)
	for i, data := range images {
		// 0 says 256 pixels.
		side := uint8(pictures[i].Bounds().Dx() % 256)
		write(side, side, uint8(0), uint8(0), uint16(1), uint16(32), uint32(len(data)), uint32(offset))
		offset += len(data)
	}
	for _, data := range images {
		out.Write(data)
	}
	return out.Bytes(), nil
}
