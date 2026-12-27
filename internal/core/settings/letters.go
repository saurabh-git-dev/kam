package settings

import (
	"kam/internal/core/app"
	"kam/internal/platform/email"
)

// testLetter shows that mail of one kind goes out.
func testLetter(brand, origin, kind string) email.Letter {
	return email.Letter{Subject: "Test message from " + brand, Kind: "Test", Title: "Email from " + brand + " works",
		Parts: []email.Part{{Text: "This server can send mail of this kind: " + kind + "."}},
		Why:   "Sent because someone asked for a test in the email settings of " + origin + "."}
}

// EmailSamples are this area's emails with made-up content, for `kam email-previews`.
func EmailSamples(brand, origin string) []email.Sample {
	return []email.Sample{{Name: "Test message", When: "Someone presses Send a test in the email settings.", Letter: testLetter(brand, origin, kindNames[app.Notifications])}}
}
