package intent

import "testing"

// everyday holds messages written the way people write in Slack: short, polite, with typos and filler (ATL-250).
// ATL-42 and ATL-43 exist; other keys don't. A remark such as "ATL-42 is done" is asked about rather than saved, so the
// sender can keep it as a comment instead; that is "change" without "!".
var everyday = []struct{ message, want string }{
	// Asking about one item.
	{"hey pilot, what's up with ATL-42?", "show"}, {"any update on ATL-42?", "show"}, {"ATL-42 status pls", "show"},
	{"where are we on ATL-42", "show"}, {"how is ATL-42 going?", "show"}, {"is ATL-42 still in progress?", "show"},
	{"who's on ATL-42", "show"}, {"atl42?", "show"}, {"ATL 42", "show"}, {"ATL--42", "show"}, {"ATL-----42", "show"},
	{"#ATL-42", "show"}, {"can u check ATL-42", "show"}, {"quick q: is ATL-42 merged yet?", "show"},
	{"what's left on ATL-42?", "show"}, {"ATL-42 eta?", "show"}, {"when will ATL-42 be done?", "show"},

	// Finding work by topic.
	{"is anyone looking at the login bug?", "find"}, {"do we have a task for dark mode?", "find"},
	{"is the recent restructure task done?", "find"}, {"what happened to the export button issue?", "find"},
	{"any tickets about slack emojis?", "find"}, {"search for onboarding emails", "find text=onboarding emails"},
	{"find the task about rate limits", "find"}, {"which task is about stale cookies?", "find"},
	{"did we ever fix the safari crash?", "find"}, {"is there an item for the billing page", "find"},

	// Summaries.
	{"Give me summary of project restructuring", "find text=project restructuring"}, {"give me a quick recap of the release work", "find text=release work"},
	{"summarize ATL-42", "show"}, {"summary of ATL-42", "show"}, {"can I get an overview of ATL-42?", "show"}, {"status update on the billing page", "find text=billing page"},

	// Changing status, politely or tersely.
	{"ATL-42 done", "change status=done"}, {"ATL-42 is done", "change status=done"}, {"done with ATL-42", "change status=done"},
	{"pls close ATL-42", "change options=done,cancelled"}, {"close ATL-42 thx", "change options=done,cancelled"}, {"ATL-42 -> done", "change status=done"},
	{"ATL-42 → in review", "change status=review"}, {"I'm starting ATL-42", "change status=progress"}, {"starting on ATL-42 now", "change status=progress"},
	{"I finished ATL-42", "change status=done"}, {"ATL-42 can be closed", "change options=done,cancelled"}, {"move atl42 to review", "change! status=review"},
	{"put ATL-42 back in backlog", "change! status=backlog"}, {"we're not doing ATL-42 anymore", "change status=cancelled"},

	// Assigning and other fields.
	{"assign ATL-42 to me", "change! assignee=me"}, {"I'll take ATL-42", "change assignee=me"}, {"give ATL-42 to Sam", "change! assignee=p-sam"},
	{"ATL-42 is mine", "change assignee=me"}, {"unassign ATL-42", "change! assignee=none"}, {"make ATL-42 urgent", "change! priority=urgent"},
	{"ATL-42 is high priority", "change priority=high"}, {"ATL-42 due friday", "change! due=2026-12-18"},

	// Creating work.
	{"create a task to fix the login page", "create text=Fix the login page"}, {"new bug: export crashes on safari", "create"},
	{"add a todo to write release notes", "create"}, {"can you make a ticket for the dark mode toggle?", "create"},
	{"log a bug - search returns nothing for emojis", "create"}, {"todo: update the README", "create"},

	// Comments.
	{"ATL-42: deployed to staging", "comment! text=deployed to staging"}, {"note on ATL-42 - waiting on design", "comment! text=waiting on design"},
	{"add to ATL-42 that the fix is in review", "comment! text=the fix is in review"}, {"ATL-42 fyi the tests are flaky", "comment! text=fyi the tests are flaky"},

	// Help and chatter.
	{"help", "help"}, {"what can you do?", "help"}, {"thanks!", "ignore"}, {"thank you pilot", "ignore"}, {"👍", "ignore"},
}

func TestEveryday(t *testing.T) {
	checkExamples(t, everyday)
}
