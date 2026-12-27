package people

import "kam/internal/platform/email"

// The emails of this area, and EmailSamples with made-up content for `kam email-previews`.

// inviteLetter invites someone whose account was just made, with a link to choose a password.
func inviteLetter(brand, origin, by, name, address, link string) email.Letter {
	return email.Letter{Subject: by + " invited you to " + brand, Kind: "Invitation", Meta: "link works for 3 days", Title: by + " invited you to " + brand,
		Parts:  []email.Part{{Text: "Hello " + name + ", choose a password to start. The link works once."}},
		Button: email.Link{Label: "Choose a password", URL: link},
		After:  "After that you sign in with " + address + " at " + origin + ".",
		Why:    "Sent because " + by + " added " + address + " to " + brand + "."}
}

// passwordLinkLetter carries a link to choose a password that someone who manages accounts sent.
func passwordLinkLetter(brand, by, name, link string) email.Letter {
	return email.Letter{Subject: "Choose your " + brand + " password", Kind: "Password", Meta: "link works for 24 hours", Title: "Choose your password",
		Parts:  []email.Part{{Text: "Hello " + name + ", " + by + " sent you a link to choose a password for your " + brand + " account."}},
		Button: email.Link{Label: "Choose a password", URL: link},
		After:  "The link works once. If you did not expect this, ignore this message. Your password stays as it is.",
		Why:    "Sent because " + by + " asked for it in " + brand + "."}
}

func EmailSamples(brand, origin string) []email.Sample {
	return []email.Sample{
		{Name: "Invitation", When: "Someone who manages accounts adds a person and invites them by email.", Letter: inviteLetter(brand, origin, "Dana Ortiz", "Sam", "sam@example.org", origin+"/password#sample")},
		{Name: "Password link", When: "Someone who manages accounts emails a person a link to choose a password.", Letter: passwordLinkLetter(brand, "Dana Ortiz", "Sam", origin+"/password#sample")},
	}
}
