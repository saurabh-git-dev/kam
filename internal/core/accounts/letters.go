package accounts

import "kam/internal/platform/email"

// The emails of this area. Each is a function of what it says, and EmailSamples shows every one with made-up
// content, which `kam email-previews` draws.

// codeLetter carries a code to sign in or, when confirming, to confirm that it is them while signed in.
func codeLetter(brand, name, address, code string, confirming bool) email.Letter {
	kind, title, page := "Sign-in code", "Your code to sign in", "the sign-in page"
	warning := "If you did not try to sign in, someone knows your password. Change it now."
	if confirming {
		kind, title, page = "Confirmation code", "Your code to confirm that it is you", "the page that asked for it"
		warning = "If you did not ask for it, someone may be using your account: sign out everywhere and tell the person who runs " + brand + "."
	}
	return email.Letter{Subject: code + " is your " + brand + " code", Kind: kind, Meta: "works for 10 minutes", Title: title, Parts: []email.Part{
		{Code: code[:3] + " " + code[3:]},
		{Text: "Hello " + name + ", enter it on " + page + ". It works once. " + brand + " never asks you for it by phone or message."},
		{Small: warning},
	}, Why: "Sent to " + address + " about your " + brand + " account."}
}

// resetLetter carries the link that a person asked for to choose a new password.
func resetLetter(brand, name, address, link string) email.Letter {
	return email.Letter{Subject: "Choose a new " + brand + " password", Kind: "Password", Meta: "link works for 30 minutes", Title: "Choose a new password",
		Parts:  []email.Part{{Text: "Hello " + name + ", someone asked for a new password for your " + brand + " account."}},
		Button: email.Link{Label: "Choose a password", URL: link},
		After:  "The link works once. If you did not ask for this, ignore this message. Your password stays as it is.",
		Why:    "Sent to " + address + " about your " + brand + " account."}
}

// welcomeLetter greets a person at their first sign-in.
func welcomeLetter(brand, origin, name string) email.Letter {
	return email.Letter{Subject: "Welcome to " + brand, Kind: "Welcome", Tone: email.Good, Title: "Welcome to " + brand + ", " + name,
		Parts: []email.Part{
			{Text: "Your account is ready. " + brand + " keeps your team's projects, work items and decisions in one place."},
			{Text: "1. [Open your inbox](" + origin + "/inbox) to see what is waiting for you.\n2. [Choose what you are told about](" + origin + "/settings/notifications), and how often."},
		},
		Button: email.Link{Label: "Open " + brand, URL: origin},
		Why:    "You get this once, because you signed in to " + brand + " for the first time."}
}

func EmailSamples(brand, origin string) []email.Sample {
	return []email.Sample{
		{Name: "Welcome", When: "Once, the first time a person signs in.", Letter: welcomeLetter(brand, origin, "Sam")},
		{Name: "Sign-in code", When: "A person asks for a code as their second step.", Letter: codeLetter(brand, "Sam", "sam@example.org", "482913", false)},
		{Name: "Confirmation code", When: "A signed-in person confirms that it is them before something sensitive.", Letter: codeLetter(brand, "Sam", "sam@example.org", "731064", true)},
		{Name: "New password", When: "A person asks for a link to choose a new password.", Letter: resetLetter(brand, "Sam", "sam@example.org", origin+"/password#sample")},
	}
}
