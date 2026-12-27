package backups

import (
	"time"

	"kam/internal/platform/email"
)

// failureLetter tells someone who runs this kam that a backup failed, with what went wrong.
func failureLetter(brand, title, body, link string, at time.Time) email.Letter {
	return email.Letter{Subject: brand + ": " + title, Kind: "Server notice", Meta: at.UTC().Format("2 Jan, 15:04 UTC"), Tone: email.Bad, Title: title,
		Parts: []email.Part{{Quote: body}}, Button: email.Link{Label: "Open backups", URL: link},
		Why: "You get this because you run " + brand + ". It comes at most once a day while backups fail."}
}

// EmailSamples are this area's emails with made-up content, for `kam email-previews`.
func EmailSamples(brand, origin string) []email.Sample {
	return []email.Sample{{Name: "Backup failed", When: "To everyone with the Root role, at most once a day while a backup fails.",
		Letter: failureLetter(brand, "Database backup failed", "The storage refused the upload: 403 Forbidden.", origin+settingsPage, time.Date(2026, 12, 27, 2, 10, 0, 0, time.UTC))}}
}
