package settings

import (
	"math"
	"regexp"
	"strconv"
)

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// darkBackground is the page of kam's dark theme, which the accent stands on there.
const darkBackground = "#111318"

// BrandColorProblem says why a colour can't be the workspace's accent, or "" when it can. White text on it must be
// readable in the light theme (4.5:1), and it must stand out from the page of the dark theme (3:1). An empty colour is
// kam's own.
func BrandColorProblem(color string) string {
	if color == "" {
		return ""
	}
	if !hexColor.MatchString(color) {
		return "Give the colour as # and six hex digits, such as #2563eb."
	}
	if contrast(color, "#ffffff") < 4.5 {
		return "White text on this colour is hard to read. Choose a darker one."
	}
	if contrast(color, darkBackground) < 3 {
		return "This colour is hard to see in the dark theme. Choose a lighter one."
	}
	return ""
}

func contrast(a, b string) float64 {
	la, lb := luminance(a), luminance(b)
	return (math.Max(la, lb) + 0.05) / (math.Min(la, lb) + 0.05)
}

func luminance(color string) float64 {
	channel := func(at int) float64 {
		v, _ := strconv.ParseUint(color[at:at+2], 16, 8)
		c := float64(v) / 255
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(1) + 0.7152*channel(3) + 0.0722*channel(5)
}
