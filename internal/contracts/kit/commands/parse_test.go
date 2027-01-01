package commands

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"kam/internal/platform/support"
)

var statuses = []Status{
	{ID: "backlog", Name: "Backlog", Group: "backlog"}, {ID: "todo", Name: "Todo", Group: "unstarted"},
	{ID: "progress", Name: "In Progress", Group: "started", Aliases: []string{"open", "progress", "in-progress"}}, {ID: "review", Name: "In Review", Group: "started"},
	{ID: "done", Name: "Done", Group: "completed"}, {ID: "cancelled", Name: "Cancelled", Group: "cancelled"},
}

// Each example names the expected result as "action", "action!" when Pilot may save it without asking, and then the
// values that matter. "thread" examples are sent in a thread linked to ATL-1.
var examples = []struct{ message, want string }{
	{"ATL-42", "show"}, {"atl-42", "show"}, {"show me ATL-42", "show"}, {"open ATL-42", "show"}, {"status of ATL-42", "show"},
	{"what's the status of ATL-42?", "show"}, {"is ATL-42 done?", "show"}, {"is ATL-42 done", "show"}, {"who is working on ATL-42?", "show"},
	{"can we close ATL-42?", "show"}, {"should we mark ATL-42 as done?", "show"}, {"ATL-42?", "show"}, {"ATL-42 done?", "show"},
	{"edit ATL-42", "show"}, {"update ATL-42", "show"}, {"details for ATL-42", "show"}, {"comment on ATL-42", "show"}, {"the bug ATL-42", "show"},
	{"has ATL-42 been deployed", "show"}, {"why was ATL-42 cancelled?", "show"}, {"did someone mark ATL-42 as done?", "show"},
	{"search export button", "find text=export button"}, {"find login issues", "find text=login issues"}, {"list urgent bugs", "find text=urgent bugs"},
	{"what do we have on rate limits?", "find"}, {"who owns billing?", "find"}, {"is anyone working on search?", "find"},

	{"mark ATL-42 as done", "change! status=done"}, {"Mark ATL-42 as Done.", "change! status=done"}, {"mark ATL-42 done", "change! status=done"},
	{"please mark ATL-42 as done", "change! status=done"}, {"can you mark ATL-42 as done?", "change! status=done"}, {"hey, could you please mark ATL-42 as done thanks", "change! status=done"},
	{"mark task ATL-42 as completed", "change! status=done"}, {"mark as done ATL-42", "change! status=done"}, {"set ATL-42 to done", "change! status=done"},
	{"move ATL-42 to in progress", "change! status=progress"}, {"move ATL-42 to In Review", "change! status=review"}, {"move ATL-42 back to todo", "change! status=todo"},
	{"move ATL-42 into the backlog", "change! status=backlog"}, {"put ATL-42 in review", "change! status=review"}, {"set the status of ATL-42 to done", "change! status=done"},
	{"set ATL-42 status to done", "change! status=done"}, {"change ATL-42's status to cancelled", "change! status=cancelled"}, {"update ATL-42 status to to do", "change! status=todo"},
	{"change ATL-42 from todo to done", "change! status=done"}, {"move ATL-42 to the review column", "change! status=review"}, {"set ATL-42 status: done", "change! status=done"},
	{"complete ATL-42", "change! status=done"}, {"finish ATL-42", "change! status=done"}, {"resolve ATL-42", "change! status=done"}, {"cancel ATL-42", "change! status=cancelled"},
	{"reopen ATL-42", "change! status=todo"}, {"mark ATL-42 as wontfix", "change! status=cancelled"}, {"mark ATL-42 as open", "change! status=progress"},
	{"ATL-42 mark as done", "change! status=done"}, {"would you mark ATL-42 as done", "change! status=done"}, {"mark ATL-42 as done and assign it to me", "change! status=done assignee=me"},
	{"set ATL-42 as in progress and assign to @member:U123", "change! status=progress member=U123"},
	{"close ATL-42", "change options=done,cancelled"}, {"start ATL-42", "change options=progress,review"}, {"mark ATL-42 as closed", "change options=done,cancelled"},

	{"set ATL-42 to urgent", "change! priority=urgent"}, {"make ATL-42 high priority", "change! priority=high"}, {"set priority of ATL-42 to low", "change! priority=low"},
	{"set ATL-42 priority to medium", "change! priority=medium"}, {"change the priority of ATL-42 to high", "change! priority=high"}, {"mark ATL-42 as critical", "change! priority=urgent"},
	{"set ATL-42 priority to none", "change! priority=none"}, {"make ATL-42 a bug", "change! type=bug"}, {"change ATL-42 type to story", "change! type=story"},
	{"turn ATL-42 into an epic", "change! type=epic"}, {"mark ATL-42 as a bug", "change! type=bug"}, {"mark ATL-42 as done and urgent", "change! status=done priority=urgent"},
	{"set ATL-42 to in progress, high priority", "change! status=progress priority=high"},
	{"assign ATL-42 to @member:U123", "change! member=U123"}, {"assign ATL-42 to @member:aB12", "change! member=aB12"}, {"assign @member:U123 to ATL-42", "change! member=U123"}, {"assign ATL-42 to me", "change! assignee=me"},
	{"assign me to ATL-42", "change! assignee=me"}, {"give ATL-42 to @member:U123", "change! member=U123"}, {"reassign ATL-42 to Sam Lee", "change! assignee=p-sam"},
	{"assign ATL-42 to sam", "change! assignee=p-sam"}, {"unassign ATL-42", "change! assignee=none"}, {"remove the assignee from ATL-42", "change! assignee=none"},
	{"assign ATL-42 to alex", "unsure"}, {"assign ATL-42 to someone", "unsure"}, {"assign ATL-42", "unsure"},

	// Today is Saturday 12 December 2026.
	{"ATL-42 due friday", "change! due=2026-12-18"}, {"set ATL-42 due tomorrow", "change! due=2026-12-13"}, {"set the due date of ATL-42 to 20 Dec", "change! due=2026-12-20"},
	{"set ATL-42 deadline to next monday", "change! due=2026-12-14"}, {"change ATL-42 due date to Dec 5th", "change! due=2027-12-05"}, {"ATL-42 due date: 2027-01-31", "change! due=2027-01-31"},
	{"remove the due date from ATL-42", "change! due=none"}, {"ATL-42 is due friday", "change due=2026-12-18"}, {"mark ATL-42 as urgent and due in 2 weeks", "change! priority=urgent due=2026-12-26"},
	{"set ATL-42 due 31 feb", "unsure"}, {"set ATL-42 due 3/4", "unsure"}, {"set ATL-42 due soon", "unsure"}, {"when is ATL-42 due?", "show"}, {"is ATL-42 due friday?", "show"},
	{"create a task to update the docs by friday", "create type=task due=2026-12-18 text=Update the docs"}, {"create a bug: login fails, due tomorrow", "create type=bug due=2026-12-13 text=Login fails"},
	{"create a task to review code written by may", "create type=task text=Review code written by may"}, {"create a task to send the report by email", "create type=task text=Send the report by email"},

	// Remarks that sound like a change are offered, not saved.
	{"ATL-42 is done", "change status=done"}, {"ATL-42 done", "change status=done"}, {"I think ATL-42 is urgent", "change priority=urgent"}, {"ATL-42 is a bug", "change type=bug"},
	{"ATL-42 should be in progress", "change status=progress"}, {"ATL-42 looks done", "change status=done"}, {"maybe ATL-42 is done", "change status=done"},
	{"fixed ATL-42", "change status=done"}, {"ATL-42 is fixed", "change status=done"}, {"ATL-42 is done, deployed to staging", "change status=done"},
	{"ATL-42 is now in review", "change status=review"}, {"ATL-42 is closed", "change options=done,cancelled"},

	// Nothing is changed or saved when the message is negative, unsure or only partly understood.
	{"don't mark ATL-42 as done", "unsure"}, {"do not close ATL-42", "unsure"}, {"ATL-42 is not done", "unsure"}, {"ATL-42 isn't done yet", "unsure"},
	{"never close ATL-42 without review", "unsure"}, {"maybe close ATL-42", "unsure"}, {"we should close ATL-42", "unsure"}, {"we could move ATL-42 to done", "unsure"},
	{"mark ATL-42 as done when the release ships", "unsure"}, {"mark ATL-42 as done if tests pass", "unsure"}, {"mark ATL-42 as done tomorrow", "unsure"},
	{"mark ATL-42 as shipped", "unsure"}, {"mark ATL-42 as done but not urgent", "unsure"}, {"set ATL-42 priority to done", "unsure"}, {"mark ATL-42", "unsure"},
	{"set ATL-42 to done and done", "unsure"}, {"delete ATL-42", "unsure"}, {"archive ATL-42", "unsure"}, {"remind me about ATL-42 tomorrow", "unsure"},
	{"merge ATL-42", "unsure"}, {"rename ATL-42 to Login", "unsure"}, {"move ATL-42 to the next cycle", "unsure"}, {"ATL-42 might be flaky on CI", "unsure"},
	{"are you able to close ATL-42", "show"}, {"you broke ATL-42 again", "unsure"}, {"tell @member:U123 about ATL-42", "unsure"}, {"ATL-42 nice", "unsure"},
	{"mark everything except ATL-42 as done", "unsure"}, {"undo ATL-42", "unsure"}, {"ATL-42 should work now", "unsure"}, {"if ATL-42 is done we can ship", "unsure"},

	{"mark ATL-42 as not done", "unsure"}, {"mark ATL-42 as done, not really", "unsure"}, {"I will mark ATL-42 as done", "unsure"}, {"Sam said mark ATL-42 as done", "unsure"},
	{"@member:U123 please mark ATL-42 as done", "unsure"}, {"@member:U123 can you review ATL-42", "unsure"}, {"assign ATL-42 to @member:U123 and @member:U456", "unsure"}, {"ATL-42 update the docs", "unsure"},
	{"add tests to ATL-42", "unsure"}, {"add ATL-42 to the sprint", "unsure"}, {"write a comment on ATL-42", "unsure"},

	{"we closed ATL-42 yesterday", "comment! text=we closed ATL-42 yesterday"}, {"nobody is working on ATL-42", "comment!"}, {"need more info on ATL-42", "comment!"},
	{"ATL-42 the login fix works on staging", "comment! text=the login fix works on staging"}, {"ATL-42: deployed to staging this morning", "comment! text=deployed to staging this morning"},
	{"ATL-42 - the export now takes 4 seconds", "comment! text=the export now takes 4 seconds"}, {"the fix for ATL-42 is live in production", "comment! text=the fix for ATL-42 is live in production"},
	{"deployed the fix for ATL-42", "comment! text=deployed the fix"}, {"ATL-42 doesn't work on Safari", "comment! text=ATL-42 doesn't work on Safari"},
	{"ATL-42 is blocked by the payments API", "comment! text=ATL-42 is blocked by the payments API"}, {"ATL-42 needs a design review from Sam", "comment! text=ATL-42 needs a design review from Sam"},
	{"ATL-42 the fix works now", "comment! text=the fix works now"}, {"ATL-42 the client sent new logs", "comment! text=the client sent new logs"},
	{"ATL-42 handles UTF-8 file names now", "comment! text=handles UTF-8 file names now"}, {"customer confirmed ATL-42 fixes the import", "comment! text=customer confirmed ATL-42 fixes the import"},
	{"comment on ATL-42: Is this done?", "comment! text=Is this done?"}, {"comment on ATL-42 tested on iOS", "comment! text=tested on iOS"},
	{"add a comment to ATL-42: mark as done after QA", "comment! text=mark as done after QA"}, {"add a note to ATL-42 that the API changed", "comment! text=the API changed"},
	{"note on ATL-42: maybe close this next week", "comment! text=maybe close this next week"}, {"leave a comment on ATL-42 saying we ship Friday", "comment! text=we ship Friday"},
	{"ATL-42 see https://example.test/ATL-99 for the logs", "comment! text=see https://example.test/ATL-99 for the logs"},
	// The item is left out when it only says where the comment goes.
	{"we reviewing the last changes done in the ui for ATL-42", "comment! text=we reviewing the last changes done in the ui"}, {"we shipped the new export (ATL-42)", "comment! text=we shipped the new export"},
	{"the client approved the design, ATL-42", "comment! text=the client approved the design"}, {"for ATL-42 the client approved the design", "comment! text=the client approved the design"}, {"more logs attached for the bug ATL-42.", "comment! text=more logs attached"},
	{"everyone here is working on ATL-42", "comment! text=everyone here is working on ATL-42"}, {"the launch still depends on ATL-42", "comment! text=the launch still depends on ATL-42"},
	{"@member:U123 we reviewing the last changes done in the ui for ATL-42", "comment! text=@member:U123 we reviewing the last changes done in the ui"}, {"@member:U123 mark ATL-42 as done", "unsure"}, {"@member:U123 can you check ATL-42", "unsure"}, {"@member:U123 close ATL-42", "unsure"},
	{"we reviewing ATL-42 the last changes done in the ui", "comment! text=we reviewing the last changes done in the ui"}, {"we are testing ATL-42 last changes on staging", "comment! text=we are testing last changes on staging"},
	{"we finished the review for ATL-42 and shipped it", "comment! text=we finished the review and shipped it"}, {"the new build (ATL-42) went out to testers", "comment! text=the new build went out to testers"},
	{"[ATL-42] the client sent new logs", "comment! text=the client sent new logs"}, {"we are reviewing, ATL-42, the last changes", "comment! text=we are reviewing the last changes"},
	{"we are closing ATL-42 this week", "comment! text=we are closing ATL-42 this week"}, {"we shipped ATL-42 the other day", "comment! text=we shipped ATL-42 the other day"}, {"we tested ATL-42 the login works", "comment! text=we tested ATL-42 the login works"},
	{"after ATL-42 the import broke", "comment! text=after ATL-42 the import broke"}, {"we are testing ATL-42 this morning", "comment! text=we are testing ATL-42 this morning"}, {"ATL-42 logs attached `mark as done`", "comment! text=logs attached `mark as done`"},

	{"create a task to rotate the API keys", "create type=task text=Rotate the API keys"}, {"create task rotate the API keys", "create type=task text=Rotate the API keys"},
	{"please create a bug for the broken export", "create type=bug text=The broken export"}, {"create a bug: export crashes on Safari", "create type=bug text=Export crashes on Safari"},
	{"can you create a ticket for login timeouts?", "create type=bug text=Login timeouts"}, {"new task: write release notes", "create type=task text=Write release notes"},
	{"file a bug report about missing invoices", "create type=bug text=Missing invoices"}, {"add a high priority bug that checkout fails", "create type=bug priority=high text=Checkout fails"},
	{"we need a task to clean up old logs", "create type=task text=Clean up old logs"}, {"bug: export crashes on Safari", "create type=bug text=Export crashes on Safari"},
	{"todo: rotate keys", "create type=task text=Rotate keys"}, {"create an epic called Billing", "create type=epic text=Billing"}, {"feature request: dark mode", "report type=story"},
	{"create a story in ATL for saved filters", "create! type=story project=ATL text=Saved filters"}, {"create a task for this", "create type=task text="}, {"create a task", "create type=task text="},
	{"create a bug from this thread", "create type=bug text="}, {"create a task to support UTF-8", "create type=task text=Support UTF-8"}, {"create a task to follow up on ATL-42", "create type=task text=Follow up on ATL-42"},
	{"open a ticket about slow search", "create type=task text=Slow search"}, {"create a task in XYZ to test", "create type=task project="},

	{"create an ATL todo item - slack emojis(status, labels etc are bigger than the texts)? add a Need Information label. and assign to @member:U123",
		"create! project=ATL word=todo group=unstarted labels=Need_Information who=@member:U123 type=task text=Slack emojis(status, labels etc are bigger than the texts)"},
	{"create an ATL task to fix the login page", "create! project=ATL text=Fix the login page"}, {"create an atl task to fix the login page", "create! project=ATL text=Fix the login page"},
	{"create a new ATL backlog bug: export fails", "create! project=ATL word=backlog type=bug text=Export fails"},
	{"create an ATL item to tidy the docs, label it Docs and Needs Review and give it to Sam Lee", "create! project=ATL labels=Docs,Needs_Review who=Sam_Lee text=Tidy the docs"},
	{"create a task to tidy the docs in ATL, status in progress, assign it to me", "create! project=ATL word=in_progress who=me text=Tidy the docs"},
	{"create a todo item in ATL: update the guide and set it to in review", "create! project=ATL word=in_review text=Update the guide"},
	{"add an ATL task to rotate keys and make it urgent", "create! project=ATL priority=urgent text=Rotate keys"},
	{"create an ATL task: clean up the labels etc in the sidebar", "create! project=ATL labels= text=Clean up the labels etc in the sidebar"},
	{"create an ATL task to label printers", "create! project=ATL labels= text=Label printers"},
	{"create an ATL task to support login and assign to the team lead", "create project=ATL who= text=Support login"},
	// "@Nora" typed as plain text is a name. An instruction that isn't understood is never left in the title or saved without asking.
	{"create an ATL todo item - slack emojis(status, labels etc are bigger than the texts)? add a Need Information label. and assign to @Nora",
		"create! project=ATL word=todo labels=Need_Information who=Nora text=Slack emojis(status, labels etc are bigger than the texts)"},
	{"create an ATL todo item - slack emojis(status, labels etc are bigger than the texts)? add a Need Information label. and assign to @Nora and @Sam", "create project=ATL labels= who= text=Slack emojis(status, labels etc are bigger than the texts)"},
	{"create an ATL task to fix login, label it with something (maybe)", "create project=ATL labels= text=Fix login"},
	{"create an ATL task: the emoji sizes in the sidebar are much bigger than the text next to them and someone should assign this to design", "create project=ATL"},
	{"create an ATL task?", "create project=ATL text="}, {"create an ATL task to fix login?", "create project=ATL text=Fix login"},
	{"create an ATL todo item to fix login, set it to done and to backlog", "create! project=ATL word=done_and_to_backlog text=Fix login"},
	{"create an XYZ task to fix login", "create project= unknown=XYZ text=Fix login"}, {"create a task to fix login, project XYZ", "create project= unknown=XYZ text=Fix login"},
	{"create an URGENT task to fix login", "create project= unknown= priority=urgent text=Fix login"},
	{"create a item - slack emojis are big? add a Need Information label", "create project= labels=Need_Information text=Slack emojis are big"},

	{"report a bug: checkout fails", "create type=bug text=Checkout fails"}, {"there's a bug in checkout", "report type=bug"},

	{"There is one issue with Golf touchscreen in newer versions we need to fix that urgently", "report type=bug priority=urgent group=unstarted text=Issue with Golf touchscreen in newer versions"},
	{"There is one issue with Golf touchscreen in newer versions we need to fix that", "report type=bug priority= group=unstarted text=Issue with Golf touchscreen in newer versions"},
	{"portal is down for everyone", "report type=bug priority=urgent group=unstarted"}, {"create a bug: checkout fails, this is urgent", "create type=bug priority=urgent group=unstarted text=Checkout fails"},
	{"create a task to renew the certificate asap", "create type=task priority=urgent group=unstarted text=Renew the certificate"}, {"the invoice page is slow for many customers", "report priority=high group=unstarted"},
	{"typo on the pricing page, no rush", "report priority=low group=backlog text=Typo on the pricing page"}, {"the export is wrong but not urgent", "report type=bug priority=low group=backlog"},
	{"create a low priority task to tidy the docs", "create priority=low group=backlog text=Tidy the docs"}, {"create an urgent bug: login loops", "create type=bug priority=urgent group=unstarted text=Login loops"},
	{"create a task to update the docs before the release", "create priority= group=unstarted text=Update the docs before the release"}, {"create a task to update the docs", "create priority= group=unstarted"},
	{"customers want a dark theme eventually", "report priority=low group=backlog"}, {"add a task to the backlog: migrate logs", "create group=backlog"}, {"we found a problem with saved filters", "report type=bug group=unstarted text=Problem with saved filters"},
	// New work starts in Todo. Only words that put it aside send it to the backlog, and a named status always wins.
	{"create an ATL task to fix the login page", "create! project=ATL group=unstarted text=Fix the login page"},
	{"create an ATL task: idea for later: dark mode for the board", "create! project=ATL group=backlog"},
	{"create a task to add dark mode someday", "create group=backlog text=Add dark mode someday"}, {"create a task, not now: tidy the css", "create group=backlog"},
	{"create a task to try a new font, nice to have", "create group=backlog"}, {"maybe we could add a dark theme to the board", "report group=backlog"},
	{"create an ATL task to fix the login page, status in progress", "create! project=ATL word=in_progress group=started text=Fix the login page"},
	{"create an ATL backlog task to fix the login page", "create! project=ATL word=backlog group=backlog text=Fix the login page"},
	{"create an ATL todo item: idea for later, dark mode", "create! project=ATL word=todo group=unstarted"},
	{"ATL-42 is todo", "change status=todo"}, {"mark ATL-42 as a bug, urgent and todo", "change! type=bug priority=urgent status=todo"},

	{"create a task from this discussion", "create from=thread type=task text="}, {"create a task from this thread please", "create from=thread text="}, {"can you create a bug from our conversation?", "create from=thread type=bug text="},
	{"create a task based on all the messages above", "create from=thread text="}, {"create a task by summarizing this discussion", "create from=thread text="}, {"turn this thread into a task", "create from=thread text="},
	{"turn this into a bug", "create from=thread type=bug text="}, {"make this a high priority task", "create from=thread priority=high text="}, {"create a task for this", "create from=thread text="},
	{"read our discussion and create task", "create from=thread text="}, {"summarize this thread and create a bug", "create from=thread type=bug text="}, {"use the messages in this thread to create a task", "create from=thread text="},
	{"create a task from this discussion: Fix the lane tablet", "create from=thread text=Fix the lane tablet"}, {"create a task from this thread called lane tablet", "create from=thread text=Lane tablet"},
	{"create a task from this discussion in ATL and mark it urgent", "create from=thread project=ATL priority=urgent text="}, {"create a task from this discussion and assign it to me", "create from=thread text="},
	{"create a task from the whole slack thread", "create from=thread text="}, {"turn this Slack thread into a task", "create from=thread text="},
	{"create a task for this thread pool leak", "create from= text=This thread pool leak"}, {"create a task about thread safety", "create from= text=Thread safety"}, {"create a task", "create from= text="},
	{"thread|create a task from this discussion", "create from=thread text="}, {"thread|turn this thread into a bug", "create from=thread type=bug"}, {"thread|turn this into a bug", "change! type=bug"},

	{"A few updates:\nWe have made several changes in Golf and Shuffle.\n1. Golf upgraded to Unity 6\n" + strings.Repeat("These packages you can't update as they are shared by every game. ", 5), "report type=task text=Made several changes in Golf and Shuffle"},
	{"The tablet screen is slow on every lane. " + strings.Repeat("It takes a while to load the page after a game. ", 6), "report text=The tablet screen is slow on every lane"},

	{"link this to ATL-42", "link"}, {"sync this thread to ATL-42", "link"}, {"sync ATL-42", "link"}, {"unsync this from ATL-42", "unlink!"}, {"stop syncing this thread to ATL-42", "unlink!"}, {"link this thread to ATL-42", "link"}, {"attach this to ATL-42", "link"}, {"link ATL-42", "link"}, {"add this thread to ATL-42", "link"},
	{"connect this conversation with ATL-42", "link"}, {"track this under ATL-42", "link"}, {"don't link this to ATL-42", "unsure"},
	{"unlink this from ATL-42", "unlink!"}, {"unlink ATL-42", "unlink!"}, {"detach this thread from ATL-42", "unlink!"}, {"don't unlink ATL-42", "unsure"}, {"unlink this", "unsure"},

	{"the export button crashes on Safari", "report type=bug text=The export button crashes on Safari"}, {"login page is not working for new users", "report type=bug"},
	{"customers want a dark theme", "report type=task"}, {"invoices are missing the tax line", "report type=bug"}, {"mark it as done", "unsure"}, {"mark ATL-999 as done", "unsure"},
	{"ATL-999 the fix works on staging", "unsure"}, {"close the login task", "unsure"}, {"assign this to @member:U123", "unsure"}, {"Safari crash", "unsure"},
	{"thanks!", "ignore"}, {"thank you so much", "ignore"}, {"nice work", "ignore"}, {"ok", "ignore"}, {"hello", "ignore"}, {"help", "help"}, {"", "help"}, {"what can you do?", "help"},

	// Two items never guess which one is meant.
	{"mark ATL-42 and ATL-43 as done", "unsure"}, {"ATL-42 is blocked by ATL-43 until Friday", "comment"}, {"ATL-42 ATL-43", "unsure"},

	{"ATL-42 the password is hunter22", "secret"}, {"create a task to rotate ghp_abcdefghijklmnopqrstuvwxyz0123", "secret"}, {"ATL-42 token=abc123def", "secret"},
	{"create a task to rotate the API key", "create text=Rotate the API key"}, {"ATL-42 users can reset the password again", "comment!"},

	// In a thread linked to one item, that item is meant unless the message names another.
	{"thread|mark as done", "change! status=done"}, {"thread|mark this as done", "change! status=done"}, {"thread|mark this task as done", "change! status=done"}, {"thread|set it to urgent", "change! priority=urgent"},
	{"thread|assign this to @member:U123", "change! member=U123"}, {"thread|close this", "change options=done,cancelled"}, {"thread|make it a bug", "change! type=bug"}, {"thread|resolve", "change! status=done"},
	{"thread|done", "change status=done"}, {"thread|this is done", "change status=done"}, {"thread|the fix works on staging", "comment! text=the fix works on staging"},
	{"thread|is this done?", "show"}, {"thread|mark ATL-999 as done", "unsure"}, {"thread|ATL-999 works on staging today", "comment"}, {"thread|thanks", "ignore"},
	{"thread|you are doing great", "unsure"}, {"thread|create a task to add tests", "create text=Add tests"}, {"thread|comment: shipped to beta", "comment! text=shipped to beta"},
	{"thread|don't close this", "unsure"}, {"thread|this isn't done", "unsure"}, {"thread|mark ATL-42 as done", "change! status=done item=ATL-42"}, {"thread|the tests pass on UTF-8 input", "comment"},
	{"thread|unlink this", "unlink!"}, {"thread|unlink", "unlink!"}, {"thread|unlink this thread", "unlink!"}, {"thread|should we unlink this?", "show"},
	{"thread|problem was in the dialog button", "comment! text=problem was in the dialog button"},
	{"thread|search login errors", "find text=login errors"},
}

func underscore(value string) string { return strings.ReplaceAll(value, " ", "_") }

func TestParse(t *testing.T) {
	if len(examples) < 150 {
		t.Fatalf("only %d examples", len(examples))
	}
	checkExamples(t, examples)
}

func checkExamples(t *testing.T, list []struct{ message, want string }) {
	t.Helper()
	for _, example := range list {
		message, threaded := strings.CutPrefix(example.message, "thread|")
		message = TidyKeys(message, []string{"ATL"})
		known := Context{Service: "Slack", Statuses: statuses, Projects: []string{"ATL"}, Today: time.Date(2026, 12, 12, 23, 0, 0, 0, time.UTC), People: []Person{{"p-sam", "Sam Lee"}, {"p-alex1", "Alex Kim"}, {"p-alex2", "Alex Roy"}}}
		for _, key := range Keys(message) {
			if key == "ATL-42" || key == "ATL-43" {
				known.Items = append(known.Items, key)
			} else {
				known.Unknown = true
			}
		}
		if threaded {
			known.ThreadItem = "ATL-1"
		}
		got := Parse(message, known)
		action, details, _ := strings.Cut(example.want, " ")
		action, certain := strings.CutSuffix(action, "!")
		var options []string
		for _, status := range got.Changes.StatusOptions {
			options = append(options, status.ID)
		}
		values := map[string]string{"status": got.Changes.Status, "priority": got.Changes.Priority, "type": got.Type + got.Changes.Type, "member": got.Changes.Member,
			"assignee": got.Changes.Assignee, "options": strings.Join(options, ","), "due": got.Changes.Due, "project": got.Project, "group": got.Group, "from": map[bool]string{true: "thread"}[got.FromThread], "item": strings.Join(got.Items, ","),
			"word": underscore(got.Named.Status), "labels": underscore(strings.Join(got.Named.Labels, ",")), "who": underscore(got.Named.Assignee), "unknown": got.Named.Project}
		ok := string(got.Action) == action && got.Certain == certain
		// The text comes last because it may contain spaces and equals signs.
		details, text, hasText := strings.Cut(" "+details, " text=")
		ok = ok && (!hasText || got.Text == text)
		for pair := range strings.FieldsSeq(details) {
			name, value, _ := strings.Cut(pair, "=")
			ok = ok && values[name] == value
		}
		if action == "change" && !strings.Contains(details, "priority=") && got.Changes.Priority != "" || action == "change" && !strings.Contains(details, "status=") && got.Changes.Status != "" {
			ok = false
		}
		if !ok {
			t.Errorf("%q\n  want %s\n  got  %s certain=%v text=%q %v (rule %s)", example.message, example.want, got.Action, got.Certain, got.Text, values, got.Rule)
		}
	}
}

func TestKeysAndPeople(t *testing.T) {
	if keys := Keys("ATL-42 and atl-42, https://example.test/ATL-9 `ATL-8`\n&gt; ATL-7\nOPS-3"); !slices.Equal(keys, []string{"ATL-42", "OPS-3"}) {
		t.Errorf("unexpected keys %v", keys)
	}
	if text := NamePeople("ask @member:U123 and @member:U999", map[string]string{"U123": "@Sam"}); text != "ask @Sam and @someone" {
		t.Errorf("unexpected names %q", text)
	}
}

func FuzzParse(f *testing.F) {
	for _, example := range examples {
		f.Add(example.message)
	}
	f.Fuzz(func(t *testing.T, message string) {
		Parse(message, Context{Items: []string{"ATL-42"}, ThreadItem: "ATL-1", Statuses: statuses})
	})
}

func TestDiscuss(t *testing.T) {
	at := time.Date(2026, 12, 12, 6, 50, 0, 0, time.UTC)
	say := func(author, text string, files ...string) Message {
		at = at.Add(time.Minute)
		return Message{Author: author, Text: text, Files: files, At: at}
	}
	messages := []Message{
		say("Sam", "hi team"),
		say("Sam", "Golf touchscreen is not responding in newer versions. It's critical for the launch"),
		say("Alex", "which version?"),
		say("Sam", "It happens only on 4.2 and later, see https://example.test/log."),
		say("Priya", "ok"),
		say("Priya", "the admin password is hunter22"),
		say("Priya", "Let's roll back the driver for now", "lane.png"),
		say("Alex", "let's see"),
		say("Alex", "Does it affect the older panels?"),
	}
	got := Discuss(Intent{Type: "task"}, messages, 3000, "Slack")
	if got.Intent.Text != "Golf touchscreen is not responding in newer versions. It's critical for the launch" && got.Intent.Text != "Golf touchscreen is not responding in newer versions" || got.Intent.Type != "bug" || got.Intent.Changes.Priority != "urgent" || got.Intent.Group != "unstarted" {
		t.Errorf("unexpected draft %+v", got.Intent)
	}
	if want := []Quote{{"Sam", "It happens only on 4.2 and later, see https://example.test/log."}, {"Priya", "Let's roll back the driver for now"}}; !slices.Equal(got.Points, want) {
		t.Errorf("unexpected points %q", got.Points)
	}
	if want := []Quote{{"Alex", "Does it affect the older panels?"}}; !slices.Equal(got.Questions, want) {
		t.Errorf("unexpected questions %q", got.Questions)
	}
	for _, part := range []string{"Key points\n- Sam: It happens", "Open questions\n- Alex: Does", "Links and files\n- https://example.test/log\n- lane.png", "Sam, 12 Dec 06:52: Golf", support.SecretLeftOut} {
		if !strings.Contains(got.Details, part) {
			t.Errorf("description misses %q:\n%s", part, got.Details)
		}
	}
	if strings.Contains(got.Details, "hunter22") || strings.Contains(got.Details, "hi team") {
		t.Errorf("description has too much:\n%s", got.Details)
	}
	if calmer := Discuss(Intent{Type: "task"}, append(messages, say("Sam", "Checked again, this is not urgent")), 3000, "Slack"); calmer.Intent.Changes.Priority != "low" {
		t.Errorf("the latest word on urgency should win: %+v", calmer.Intent)
	}
	if asked := Discuss(Intent{Type: "story", Text: "Panels", Command: "create a low priority story", Changes: Changes{Priority: "low"}}, messages, 3000, "Slack"); asked.Intent.Text != "Panels" || asked.Intent.Type != "story" || asked.Intent.Changes.Priority != "low" || asked.Intent.Group != "backlog" {
		t.Errorf("the request should win: %+v", asked.Intent)
	}
	for range 60 {
		messages = append(messages, say("Sam", strings.Repeat("we should check é ", 40)))
	}
	for _, limit := range []int{500, 3000} {
		long := Discuss(Intent{Type: "task"}, messages, limit, "Slack")
		if size := utf8.RuneCountInString(long.Details); size > limit || long.Included >= long.Messages || !strings.Contains(long.Details, "more in the linked Slack thread") {
			t.Errorf("limit %d: %d characters, %d of %d messages", limit, size, long.Included, long.Messages)
		}
	}
	if empty := Discuss(Intent{Type: "task"}, []Message{say("Sam", "thanks!"), say("Sam", ":partyparrot: 👍")}, 3000, "Slack"); empty.Messages != 0 || empty.Details != "" {
		t.Errorf("nothing was said: %+v", empty)
	}
}

func TestTidyKeys(t *testing.T) {
	for input, want := range map[string]string{
		"mark atl2 as done":       "mark ATL-2 as done",
		"ATL 2 is ready":          "ATL-2 is ready",
		"see #ATL-2 and [atl-3]":  "see ATL-2 and [ATL-3]",
		"atl#2, ATL_3, ATL–4":     "ATL-2, ATL-3, ATL-4",
		"the atl 2 release":       "the atl 2 release",
		"iOS 17, UTF-8 and v2":    "iOS 17, UTF-8 and v2",
		"https://x.test/ATL2/go":  "https://x.test/ATL2/go",
		"run `atl2` first":        "run `atl2` first",
		"ATL-2 and ATL-2's tests": "ATL-2 and ATL-2's tests",
		"ATL--247 and atl---3":    "ATL-247 and ATL-3",
	} {
		if got := TidyKeys(input, []string{"ATL"}); got != want {
			t.Errorf("TidyKeys(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestBareNumber(t *testing.T) {
	for input, want := range map[string]string{
		"234":                  "ATL-234",
		" 234? ":               " ATL-234? ",
		"#234":                 "ATL-234",
		"what about #12 now":   "what about ATL-12 now",
		"in 2 days":            "",
		"3 tasks for me":       "",
		"run `#2` first":       "",
		"see https://x.test#2": "",
	} {
		number, at := BareNumber(input)
		got := ""
		if number != "" {
			got = NameNumber(input, at, "ATL-"+number)
		}
		if got != want {
			t.Errorf("BareNumber(%q) names %q, want %q", input, got, want)
		}
	}
}

func TestMatchNamed(t *testing.T) {
	choices := Choices{Project: "ATL", Statuses: statuses, Me: "p-me", Service: "Slack",
		Labels:  []Label{{"l-info", "Needs Information"}, {"l-bug", "Bug"}, {"l-a", "Review"}, {"l-b", "review"}},
		People:  []Person{{"p-me", "Casey Roe"}, {"p-nora", "Nora Diaz"}, {"p-alex1", "Alex Kim"}, {"p-alex2", "Alex Roy"}},
		Members: nil}
	shah := choices
	shah.People = []Person{{"p-me", "Casey Roe"}, {"p-shah", "Nora Shah"}}
	shah.Names = map[string]string{"UNORA2": "Nora", "UNOONE": "Sam Lee"}
	for _, name := range []string{"Blocked", "Bug", "Duplicate", "Features", "Improvements", "On Hold", "Review", "Triage"} {
		shah.Labels = append(shah.Labels, Label{"l-" + strings.ToLower(strings.ReplaceAll(name, " ", "-")), name})
	}
	choices = Choices{Project: "ATL", Statuses: statuses, Me: "p-me", Service: "Slack", Labels: choices.Labels, People: choices.People,
		Members: map[string]Person{"UNORA": {"p-nora", "Nora Diaz"}, "UOUT": {"p-out", "Robin"}}}
	for _, example := range []struct {
		named Named
		want  string
	}{
		{Named{Status: "todo", Labels: []string{"Need Information"}, Assignee: "@member:UNORA"}, "status=todo labels=l-info assignee=p-nora guesses=“Need Information” as Needs Information"},
		{Named{Status: "in progress", Labels: []string{"bugs", "BUG"}, Assignee: "me"}, "status=progress labels=l-bug assignee=p-me guesses=“bugs” as Bug"},
		{Named{Assignee: "nora"}, "assignee=p-nora guesses=“nora” as Nora Diaz"}, {Named{Assignee: "Alex Roy"}, "assignee=p-alex2"},
		{Named{Status: "started"}, "missing=“started”, which fits In Progress and In Review"},
		{Named{Status: "shipped"}, "missing=the status “shipped” in ATL"},
		{Named{Labels: []string{"Docs"}}, "missing=the label “Docs” in ATL"},
		{Named{Labels: []string{"Reviews"}}, "missing=“Reviews”, which fits Review and review"},
		{Named{Assignee: "alex"}, "missing=“alex”, which fits Alex Kim and Alex Roy"},
		{Named{Assignee: "@member:UOUT"}, "missing=Robin, who can't be assigned in ATL"},
		{Named{Assignee: "@member:UNONE"}, "missing=@member:UNONE, who hasn't connected Slack to kam yet"},
		{Named{Assignee: "sam"}, "missing=“sam”, because no one by that name can be assigned in ATL"},
		{Named{Unclear: []string{"two assignees"}}, "missing=two assignees"},
		// As on dev: the label's own name is plural, and the person is found by first name only.
		{Named{Status: "todo", Labels: []string{"Need Information"}, Assignee: "Nora"}, "status=todo labels=l-info assignee=p-shah guesses=“Need Information” as Needs Information; “Nora” as Nora Shah"},
		{Named{Labels: []string{"need info"}, Assignee: "@Nor"}, "labels=l-info assignee=p-shah guesses=“need info” as Needs Information; “Nor” as Nora Shah"},
		{Named{Labels: []string{"Neds Informaton"}, Assignee: "Norah"}, "labels=l-info assignee=p-shah guesses=“Neds Informaton” as Needs Information; “Norah” as Nora Shah"},
		{Named{Labels: []string{"blocking", "feature"}}, "labels=l-blocked,l-features guesses=“blocking” as Blocked; “feature” as Features"},
		{Named{Assignee: "@member:UNORA2"}, "assignee=p-shah guesses=“UNORA2” as Nora Shah"},
		{Named{Assignee: "@member:UNOONE"}, "missing=@member:UNOONE, who hasn't connected Slack to kam, and no one called Sam Lee can be assigned in ATL"},
		{Named{Labels: []string{"Info"}, Assignee: "Nx"}, "missing=the label “Info” in ATL; “Nx”, because no one by that name can be assigned in ATL"},
		{Named{Labels: []string{"Hold"}}, "missing=the label “Hold” in ATL"},
	} {
		in := choices
		if strings.Contains(example.want, "p-shah") || strings.Contains(example.want, "l-blocked") || strings.Contains(fmt.Sprint(example.named), "UNOONE") || strings.Contains(example.want, "“Info”") || strings.Contains(example.want, "“Hold”") {
			in = shah
		}
		found := MatchNamed(example.named, in)
		var got []string
		if found.Status != nil {
			got = append(got, "status="+found.Status.ID)
		}
		if len(found.Labels) > 0 {
			var ids []string
			for _, label := range found.Labels {
				ids = append(ids, label.ID)
			}
			got = append(got, "labels="+strings.Join(ids, ","))
		}
		if found.Assignee != nil {
			got = append(got, "assignee="+found.Assignee.ID)
		}
		if len(found.Missing) > 0 {
			got = append(got, "missing="+strings.Join(found.Missing, "; "))
		}
		if len(found.Guesses) > 0 {
			got = append(got, "guesses="+strings.Join(found.Guesses, "; "))
		}
		if strings.Join(got, " ") != example.want {
			t.Errorf("%+v\n  want %s\n  got  %s", example.named, example.want, strings.Join(got, " "))
		}
	}
}

func TestMatchNamedClose(t *testing.T) {
	choices := Choices{Project: "ATL", Statuses: statuses, Labels: []Label{{"a", "Review"}, {"b", "Reviews"}, {"c", "Bug"}},
		People: []Person{{"p1", "Alex Kim"}, {"p2", "Alex Roy"}, {"p3", "Sam Lee"}}}
	found := MatchNamed(Named{Status: "started", Labels: []string{"Reviewing", "Shiny"}, Assignee: "alex"}, choices)
	if !found.Close.Status || len(found.Close.Statuses) != 2 || len(found.Close.Labels) != 2 || len(found.Close.Labels[0].Candidates) != 2 || len(found.Close.Labels[1].Candidates) != 0 || !found.Close.Assignee || len(found.Close.People) != 2 {
		t.Fatalf("the tied candidates are missing: %+v", found.Close)
	}
	if found = MatchNamed(Named{Labels: []string{"Bug"}, Assignee: "Sam"}, choices); found.Close.Status || len(found.Close.Labels) > 0 || found.Close.Assignee {
		t.Fatalf("nothing to choose when all matched: %+v", found.Close)
	}
}

// A message that is only a greeting says its kind, which a chat service answers with a reaction; other chatter none.
func TestGreetings(t *testing.T) {
	for message, want := range map[string]string{"Thanks, that helps.": "thanks", "Thanks 🙏": "thanks", "good evening team": "evening", "Good afternoon": "afternoon", "good night": "night", "bye": "bye", "see you tomorrow": "bye", "have a nice weekend": "bye", "later we should set ATL-42 to done": "", "Thanks!": "thanks", "thank you so much": "thanks", "hi": "hello",
		"Hello everyone": "hello", "good morning": "morning", "Great work": "praise", "nice work": "praise", "well done": "praise", "ok": "", "👍": "",
		"thanks, now set ATL-42 to done": ""} {
		if got := Parse(message, Context{Service: "Slack"}); got.Greeting != want {
			t.Errorf("%q: greeting %q, want %q (%s)", message, got.Greeting, want, got.Rule)
		}
	}
}
