package imaging

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func filled(w, h int, c color.NRGBA) *image.NRGBA {
	picture := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(picture.Pix); i += 4 {
		picture.Pix[i], picture.Pix[i+1], picture.Pix[i+2], picture.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	return picture
}

func TestSquareFitsAndCentres(t *testing.T) {
	red := color.NRGBA{R: 0xff, A: 0xff}
	for _, source := range []image.Image{filled(1000, 500, red), filled(40, 80, red)} {
		out := Square(source, 64, 1, color.Transparent)
		if out.Bounds().Dx() != 64 || out.Bounds().Dy() != 64 {
			t.Fatalf("the square is %v", out.Bounds())
		}
		if got := color.NRGBAModel.Convert(out.At(32, 32)); got != red {
			t.Errorf("the middle of a %v picture is %v", source.Bounds(), got)
		}
	}
	wide := Square(filled(1000, 500, red), 64, 1, color.Transparent)
	if _, _, _, a := wide.At(32, 2).RGBA(); a != 0 {
		t.Errorf("above a wide picture is not transparent")
	}
	framed := Square(filled(100, 100, red), 100, 0.5, color.White)
	if got := color.NRGBAModel.Convert(framed.At(5, 5)); got != (color.NRGBA{0xff, 0xff, 0xff, 0xff}) {
		t.Errorf("the border is %v", got)
	}
}

func TestSquareFile(t *testing.T) {
	wide, err := PNG(filled(300, 100, color.NRGBA{G: 0xff, A: 0xff}))
	if err != nil {
		t.Fatal(err)
	}
	out, err := SquareFile(wide, 64)
	if err != nil {
		t.Fatal(err)
	}
	picture, err := png.Decode(bytes.NewReader(out))
	if err != nil || picture.Bounds().Dx() != 64 || picture.Bounds().Dy() != 64 {
		t.Fatalf("the square is %v: %v", picture, err)
	}
	if _, _, _, a := picture.At(32, 2).RGBA(); a != 0 {
		t.Errorf("above a wide picture is not transparent")
	}
	large, err := PNG(filled(Largest+1, 1, color.NRGBA{A: 0xff}))
	if err != nil {
		t.Fatal(err)
	}
	for name, file := range map[string][]byte{"too large": large, "not a picture": []byte("text")} {
		if _, err := SquareFile(file, 64); err == nil {
			t.Errorf("a file %s is squared", name)
		}
	}
}

func TestICOHoldsEachPNG(t *testing.T) {
	data, err := ICO(filled(32, 32, color.NRGBA{A: 0xff}), filled(256, 256, color.NRGBA{A: 0xff}))
	if err != nil {
		t.Fatal(err)
	}
	if count := binary.LittleEndian.Uint16(data[4:]); count != 2 {
		t.Fatalf("the ICO holds %d pictures", count)
	}
	for i, side := range []int{32, 256} {
		entry := data[6+16*i:]
		size, offset := binary.LittleEndian.Uint32(entry[8:]), binary.LittleEndian.Uint32(entry[12:])
		picture, err := png.Decode(bytes.NewReader(data[offset : offset+size]))
		if err != nil || picture.Bounds().Dx() != side {
			t.Errorf("picture %d: %v, %v", i, err, picture)
		}
		if want := uint8(side % 256); entry[0] != want {
			t.Errorf("picture %d says its side is %d", i, entry[0])
		}
	}
}
