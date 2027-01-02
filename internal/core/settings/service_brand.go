package settings

import "regexp"

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// BrandColorProblem says why a colour can't be the workspace's accent, or "" when it can. Any #rrggbb can: the web app
// works out each theme's accent from it, darker or lighter until it is readable. An empty colour is kam's own.
func BrandColorProblem(color string) string {
	if color == "" || hexColor.MatchString(color) {
		return ""
	}
	return "Give the colour as # and six hex digits, such as #2563eb."
}
