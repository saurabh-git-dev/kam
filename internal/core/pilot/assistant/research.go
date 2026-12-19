package assistant

import "strings"

// The kinds of longer work. Each belongs to one work item.
const (
	Cause = "cause"
	Plan  = "plan"
)

const researchStart = `This is a longer piece of work and not a quick question. You have up to 60 lookups, so take the time to really understand it.
Read the work item first, with its comments, files and linked work. Then find the repositories with list_code and read the code that matters: where it starts, what it calls, and who else calls it. Follow the code until you can explain it, instead of guessing from names. Look at code_history when it can explain why something is as it is. Search the wiki and earlier work items for decisions about it.
When no code can be read, say so at the top and work with what there is.
`

const causeSteps = `Find out why the problem in the work item happens. Check more than one explanation, and try to prove yourself wrong before you settle on one.
Answer with these headings:
## Cause
In two or three sentences, what goes wrong. Say how sure you are: certain from the code, likely, or only possible.
## Where
The lines that show it, each linked, with one sentence about what happens there. Quote only the few lines that matter.
## How to check it
What someone can do to see it happen, or which test would fail.
## Fix
What to change and where, and what else that could break. Do not write the whole change.
## Not clear
What you could not read or find out. Leave this out when there is nothing.
When the item does not describe a problem, or the code does not show one, say that. Never name a cause only to have one.
After that, prepare a card with suggest_changes that adds a comment with the cause, the linked lines and the fix to the work item.
`

const planSteps = `Make a plan for the work item that a developer of this team could start with today. It has to fit how the code is built now, so find the places that already do something similar.
Answer with these headings:
## Goal
One or two sentences: what is different when it is done, and what is not part of it.
## How it works today
The places in the code that matter, each linked, with one sentence each.
## Steps
A numbered list in the order to do them. Each step is small enough to finish and check on its own, and names the repository and the files to change. Say which steps can be done at the same time.
## Risks
What could go wrong or break, and how to notice it.
## Open questions
What someone has to decide first, with your suggestion. Leave this out when there is nothing.
After that, prepare two cards: suggest_new_items with one item for each step, whose parent is the work item, and suggest_changes that adds the plan to the description with add_to_description. Give each new item a description with what to do and the linked files.
`

// Researching tells the model what longer work this is. Repositories are those that the person ticked.
func Researching(kind, item string, repositories []string) string {
	steps := map[string]string{Cause: causeSteps, Plan: planSteps}[kind]
	if steps == "" {
		return ""
	}
	names := ""
	if len(repositories) > 0 {
		for i, one := range repositories {
			repositories[i] = line(one)
		}
		names = "The person chose these repositories: " + strings.Join(repositories, ", ") + ". Look in others only when the code leads there.\n"
	}
	return "The work item is " + item + ".\n" + researchStart + names + steps
}

// ResearchTitle is what the person reads as their own question.
func ResearchTitle(kind, item string) string {
	if kind == Plan {
		return "Make a plan for " + item
	}
	return "Find the cause of " + item
}
