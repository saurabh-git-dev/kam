package accounts

import (
	"time"

	"kam/internal/platform/email"
)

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
		{Code: code},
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

// notice tells a person that a way into their account changed: what, from which device and when, and what to do if
// it was not them. These always go out.
func notice(brand, origin, name, subject, title, text string, change email.Item, device string, at time.Time) email.Letter {
	if device != "" {
		change.Facts = append(change.Facts, device)
	}
	change.Facts = append(change.Facts, at.UTC().Format(noticeTime))
	return email.Letter{Subject: subject, Kind: "Security notice", Tone: email.Warn, Title: title,
		Parts: []email.Part{{Text: "Hello " + name + ", " + text}, {Item: &change},
			{Small: "If this was not you, someone else may be in your account. Choose a new password, sign out everywhere and tell the person who runs " + brand + "."}},
		Button: email.Link{Label: "Review sign-in and security", URL: origin + "/settings/security"},
		Why:    noticeWhy(brand)}
}

const noticeTime = "2 Jan 2006, 15:04 UTC"

func noticeWhy(brand string) string {
	return "Sent to keep your " + brand + " account safe. These notices always go out."
}

// passwordChangedLetter says that the password of an account was replaced.
func passwordChangedLetter(brand, origin, name, device string, at time.Time) email.Letter {
	return notice(brand, origin, name, "Your "+brand+" password was changed", "Your password was changed",
		"the password of your "+brand+" account was changed. Every other session was signed out.", email.Item{Above: "Changed", Title: "Password"}, device, at)
}

// stepNames are the second steps as people know them.
var stepNames = map[string]string{StepApp: "Authenticator app", StepPasskey: "Passkey", StepEmail: "Code by email"}

// stepAddedLetter says that a second step was added. label is the name of a passkey.
func stepAddedLetter(brand, origin, name, kind, label, device string, at time.Time) email.Letter {
	step := stepNames[kind]
	return notice(brand, origin, name, "A second step was added to your "+brand+" account", "A second step was added",
		"a new second step can now be used when you sign in to "+brand+".", email.Item{Above: "Added", Title: step, Facts: named(label)}, device, at)
}

// stepRemovedLetter says that a second step was removed, and that two-step sign-in is off when it was the last.
func stepRemovedLetter(brand, origin, name, kind, label, device string, off bool, at time.Time) email.Letter {
	text := "a second step was removed and can no longer be used to sign in to " + brand + "."
	if off {
		text += " It was your last one, so **two-step sign-in is now off**: your password alone signs you in."
	}
	return notice(brand, origin, name, "A second step was removed from your "+brand+" account", "A second step was removed",
		text, email.Item{Above: "Removed", Title: stepNames[kind], Facts: named(label)}, device, at)
}

// TwoStepResetLetter says that every second step was taken away by a person who manages accounts. The person did
// not do it themself, so it warns of no stranger and names nobody.
func TwoStepResetLetter(brand, origin, name string, at time.Time) email.Letter {
	return email.Letter{Subject: "Your second step on " + brand + " was turned off", Kind: "Security notice", Tone: email.Warn,
		Title: "Your second step was turned off",
		Parts: []email.Part{
			{Text: "Hello " + name + ", two-step sign-in was turned off for your " + brand + " account, so you can sign in without it. You were signed out on your devices. If you must have a second step, you set one up when you sign in next."},
			{Item: &email.Item{Above: "Removed", Title: "All second steps and recovery codes", Facts: []string{at.UTC().Format(noticeTime)}}},
			{Small: "If you did not ask for this, tell the person who runs " + brand + "."}},
		Button: email.Link{Label: "Sign in", URL: origin},
		Why:    noticeWhy(brand)}
}

func named(label string) []string {
	if label == "" {
		return nil
	}
	return []string{label}
}

func EmailSamples(brand, origin string) []email.Sample {
	at := time.Date(2026, 12, 27, 15, 4, 0, 0, time.UTC)
	return []email.Sample{
		{Name: "Welcome", When: "Once, the first time a person signs in.", Letter: welcomeLetter(brand, origin, "Sam")},
		{Name: "Sign-in code", When: "A person asks for a code as their second step.", Letter: codeLetter(brand, "Sam", "sam@example.org", "482913", false)},
		{Name: "Confirmation code", When: "A signed-in person confirms that it is them before something sensitive.", Letter: codeLetter(brand, "Sam", "sam@example.org", "731064", true)},
		{Name: "New password", When: "A person asks for a link to choose a new password.", Letter: resetLetter(brand, "Sam", "sam@example.org", origin+"/password#sample")},
		{Name: "Password changed", When: "A person replaced their password through a link.", Letter: passwordChangedLetter(brand, origin, "Sam", "Chrome on Windows", at)},
		{Name: "Second step added: app", When: "A person added an authenticator app.", Letter: stepAddedLetter(brand, origin, "Sam", StepApp, "", "Chrome on Windows", at)},
		{Name: "Second step added: passkey", When: "A person added a passkey, which has a name.", Letter: stepAddedLetter(brand, origin, "Sam", StepPasskey, "MacBook Touch ID", "Safari on macOS", at)},
		{Name: "Second step removed", When: "A person removed one of their second steps.", Letter: stepRemovedLetter(brand, origin, "Sam", StepEmail, "", "Chrome on Windows", false, at)},
		{Name: "Last second step removed", When: "A person removed their only second step, which turns two-step sign-in off.", Letter: stepRemovedLetter(brand, origin, "Sam", StepApp, "", "Firefox on Linux", true, at)},
		{Name: "Two-step sign-in reset", When: "Someone who manages accounts reset a person's two-step sign-in.", Letter: TwoStepResetLetter(brand, origin, "Sam", at)},
	}
}
