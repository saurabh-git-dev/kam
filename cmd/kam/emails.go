package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"

	"kam/internal/core/accounts"
	"kam/internal/core/backups"
	notifications "kam/internal/core/notifications/channels/email"
	"kam/internal/core/people"
	"kam/internal/core/settings"
	"kam/internal/platform/email"
	"kam/internal/platform/web"
)

// emailPreviews is where the page goes, in a folder that git ignores.
const emailPreviews = ".kam/email-previews.html"

// writeEmailPreviews writes one page with every email kam sends, each drawn as it goes out, with made-up content
// and the product's own icon. It needs no database and no server.
func writeEmailPreviews() error {
	const brand, site = "Acme", "acme.example"
	origin := "https://" + site
	var samples []email.Sample
	add := func(group string, areas ...[]email.Sample) {
		for _, area := range areas {
			for _, one := range area {
				one.Group = group
				samples = append(samples, one)
			}
		}
	}
	add("Account", accounts.EmailSamples(brand, origin), people.EmailSamples(brand, origin))
	add("Notifications", notifications.Samples(brand, origin))
	add("Server", backups.EmailSamples(brand, origin), settings.EmailSamples(brand, origin))
	logo := ""
	if icon, err := web.File("icon-192.png"); err == nil {
		logo = "data:image/png;base64," + base64.StdEncoding.EncodeToString(icon)
	}
	page, err := email.Preview(brand, logo, site, samples)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(emailPreviews), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(emailPreviews, []byte(page), 0o644); err != nil {
		return err
	}
	fmt.Printf("Wrote %d emails to %s\n", len(samples), emailPreviews)
	return nil
}
