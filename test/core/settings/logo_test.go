//go:build e2e

package settings

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"testing"

	"kam/test/harness"
)

// picture is a PNG of a red square, w by h pixels.
func picture(t *testing.T, w, h int) []byte {
	t.Helper()
	logo := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(logo.Pix); i += 4 {
		logo.Pix[i], logo.Pix[i+3] = 0xff, 0xff
	}
	var out bytes.Buffer
	if err := png.Encode(&out, logo); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// red says whether the middle of a PNG icon is the logo's red.
func red(t *testing.T, data []byte) bool {
	t.Helper()
	icon, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("the icon is not a PNG: %v", err)
	}
	middle := icon.Bounds().Max.Div(2)
	return color.NRGBAModel.Convert(icon.At(middle.X, middle.Y)) == color.NRGBA{R: 0xff, A: 0xff}
}

func TestLogo(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	anyone := env.NewClient("anyone")
	upload := func(c *harness.Client, data []byte) *harness.Response {
		return c.Send(t, "POST", "/api/settings/logo", "image/png", data, nil)
	}

	t.Run("only Root changes the logo", func(t *testing.T) {
		upload(people.Admin, picture(t, 256, 256)).Want(403)
		people.Viewer.Post(t, "/api/settings/logo/remove", nil).Want(403)
		upload(anyone, picture(t, 256, 256)).Want(401)
	})

	t.Run("a logo that is not a fitting PNG or JPEG is refused", func(t *testing.T) {
		upload(people.Owner, []byte("<svg xmlns='http://www.w3.org/2000/svg'/>")).Want(422)
		upload(people.Owner, picture(t, 100, 100)).Want(422)
		upload(people.Owner, make([]byte, 3<<20)).Want(413)
	})

	t.Run("the logo takes the place of the product's icons, for everyone", func(t *testing.T) {
		before := anyone.Get(t, "/icon-192.png").Want(200)
		if red(t, before.Body) {
			t.Fatal("the product's icon is already red")
		}
		upload(people.Owner, picture(t, 400, 200)).Want(204)
		for _, name := range []string{"icon-512.png", "icon-192.png", "icon-maskable-512.png", "apple-touch-icon.png"} {
			if icon := anyone.Get(t, "/"+name).Want(200); !red(t, icon.Body) {
				t.Errorf("%s is not the logo", name)
			}
		}
		ico := anyone.Get(t, "/favicon.ico").Want(200)
		if ico.Header.Get("Content-Type") != "image/x-icon" || !bytes.HasPrefix(ico.Body, []byte{0, 0, 1, 0, 2, 0}) {
			t.Errorf("favicon.ico is not an ICO of two sizes: %q", ico.Header.Get("Content-Type"))
		}
	})

	t.Run("a browser that has the logo gets 304", func(t *testing.T) {
		tag := anyone.Get(t, "/icon-192.png").Want(200).Header.Get("ETag")
		anyone.Send(t, "GET", "/icon-192.png", "", nil, http.Header{"If-None-Match": {tag}}).Want(304)
	})

	t.Run("removing the logo brings the product's icons back", func(t *testing.T) {
		people.Owner.Post(t, "/api/settings/logo/remove", nil).Want(204)
		if red(t, anyone.Get(t, "/icon-192.png").Want(200).Body) {
			t.Error("the logo is still shown")
		}
	})
}
