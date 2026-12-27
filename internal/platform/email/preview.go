package email

import (
	"bytes"
	_ "embed"
	"html/template"
)

// Sample is one email with made-up content, to look at: its name, when it is sent, and the letter.
type Sample struct {
	Group, Name, When string
	Letter            Letter
}

//go:embed preview.html
var previewHTML string

var previewTemplate = template.Must(template.New("preview").Parse(previewHTML))

// Preview is one page that shows every sample as it is sent, as HTML and as text, under the sender's name and logo.
func Preview(brand, logo, site string, samples []Sample) (string, error) {
	type shown struct {
		Sample
		HTML, Text string
	}
	type group struct {
		Name    string
		Samples []shown
	}
	var groups []group
	for _, one := range samples {
		one.Letter.Brand, one.Letter.Logo, one.Letter.Site = brand, logo, site
		html, text, err := one.Letter.Render()
		if err != nil {
			return "", err
		}
		if len(groups) == 0 || groups[len(groups)-1].Name != one.Group {
			groups = append(groups, group{Name: one.Group})
		}
		last := &groups[len(groups)-1]
		last.Samples = append(last.Samples, shown{one, html, text})
	}
	var out bytes.Buffer
	err := previewTemplate.Execute(&out, struct {
		Brand  string
		Count  int
		Groups []group
	}{brand, len(samples), groups})
	return out.String(), err
}
