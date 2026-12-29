import { Button, DialogDescription, DialogTitle } from "@kam/ui"
import { BookOpen } from "@kam/ui/icons"
import { useState } from "react"
import { Popup } from "../../SettingsParts"

type Group = { title: string; about?: string; settings: [name: string, does: string][] }

/** Each setting of the page by the name it has there, with what it does and what happens when it is reached. */
const groups: Group[] = [
    {
        title: "Words used here",
        settings: [
            ["Answer", "One reply of Pilot to a question, with everything it looks up for it."],
            [
                "Lookup",
                "One thing Pilot reads or searches while it answers: an item, a page, a file.",
            ],
            [
                "Sub session",
                "Longer work that Pilot starts on its own next to a conversation. It hands back a result when it is done.",
            ],
            [
                "Collector",
                "A helper that reads for an answer and returns only what it found. It uses a cheaper model.",
            ],
            ["Advisor", "A stronger model that Pilot may ask once on a hard question."],
            ["Card", "A message with buttons that Pilot posts in a place such as Slack."],
        ],
    },
    {
        title: "Places",
        about: "Where people can ask Pilot. Off means Pilot does not answer there; nothing is deleted.",
        settings: [],
    },
    {
        title: "Projects",
        settings: [
            [
                "The most a project may allow",
                "The ceiling for every project: read only, read and suggest, or also make clear changes. A project that chose more is held to this.",
            ],
        ],
    },
    {
        title: "Limits: how much runs at once",
        about: "They keep one person or one busy hour from using up the model. A question over a limit is refused with a reason, and can be asked again.",
        settings: [
            ["Answers at once, for the team", "How many answers Pilot writes at the same time."],
            [
                "Sub sessions at once, per person",
                "How many sub sessions one person may have working. 0 turns sub sessions off.",
            ],
            [
                "Advisor questions at once, per person",
                "How many questions to the advisor may wait for one person. Over it, Pilot decides by itself.",
            ],
        ],
    },
    {
        title: "Limits: how far one answer goes",
        about: "When an answer reaches one of these, Pilot stops looking and answers with what it has, or says that it could not finish.",
        settings: [
            ["Minutes an answer may take", "The longest one answer may run."],
            [
                "Lookups an answer may make",
                "How many things one answer may read or search. Research mode makes at least 40.",
            ],
            [
                "Tokens an answer may use",
                "The most text the model may read and write for one answer. What the provider had cached is not counted. This is the limit that bounds the cost of one answer.",
            ],
        ],
    },
    {
        title: "Limits: sub sessions, collectors and the advisor",
        settings: [
            ["Minutes a sub session may take", "The longest a sub session may work on its task."],
            [
                "Lookups a sub session or a collector may make",
                "As for an answer, but higher, because they exist to read a lot.",
            ],
            ["Minutes a collector may take", "The longest one collector may read."],
            [
                "Tokens the collectors and the advisor may use for one question",
                "One budget for all helpers of one question. 0 turns collectors and the advisor off.",
            ],
            [
                "Minutes between progress lines",
                "How often a place that shows Pilot's work is told that a sub session still runs. 0 sends none. Slack gets the end result only, whatever this says.",
            ],
        ],
    },
    {
        title: "Memory and sessions",
        settings: [
            [
                "Pilot remembers",
                "Lets Pilot save what a person asks it to remember, and use it later for that person. Off stops both; saved memories stay until the person deletes them.",
            ],
        ],
    },
    {
        title: "Advanced",
        about: "The defaults fit most teams. Change one only when you see the problem it solves.",
        settings: [
            ["Memories per person", "How many memories one person may keep."],
            [
                "Messages that wait for a busy session",
                "How many messages a person may send while Pilot still answers. The next answer takes them all.",
            ],
            [
                "Hours of quiet before a new session starts",
                "In a place such as a Slack thread, a question after this long starts a new session instead of going on in the old one.",
            ],
            [
                "Minutes to retry an answer that could not be posted",
                "How long Pilot keeps trying when the place did not take the answer. 0 tries once.",
            ],
            [
                "Minutes after a restart within which answers go on",
                "An answer that was running when the server restarted starts again if the restart took less than this. 0 never does.",
            ],
            [
                "Hours a card that creates work stays open",
                "After this, the buttons of a card that offers to create work are removed.",
            ],
            ["Hours other cards stay open", "The same for every other card."],
            [
                "Minutes between checks of an open card",
                "How often an open card is brought up to date with what changed since.",
            ],
            [
                "Recent exchanges nearby that come with a question",
                "How many of the person's last exchanges with Pilot at or near the same place Pilot reads, so that “that” or “it” makes sense. 0 sends none.",
            ],
            ["Hours those exchanges reach back", "How old such an exchange may be."],
        ],
    },
]

/** Opens the explanation of every setting on the page, in the page's order. */
export function Guide() {
    const [open, setOpen] = useState(false)
    return (
        <>
            <Button variant="outline" size="sm" onClick={() => setOpen(true)}>
                <BookOpen />
                Guide
            </Button>
            <Popup value={open} wide onClose={() => setOpen(false)}>
                {() => (
                    <>
                        <DialogTitle>Guide to places and limits</DialogTitle>
                        <DialogDescription>
                            What each setting does, in the order of the page.
                        </DialogDescription>
                        {/* The title stays in view; with it the dialog takes at most three quarters of the height. */}
                        <div className="-mr-2 grid max-h-[calc(75dvh-7rem)] content-start gap-6 overflow-y-auto pr-2 text-sm">
                            {groups.map((group) => (
                                <section key={group.title} className="grid gap-2">
                                    <h3 className="font-semibold">{group.title}</h3>
                                    {group.about && <p className="text-muted">{group.about}</p>}
                                    {group.settings.length > 0 && (
                                        <dl className="divide-y divide-line overflow-hidden rounded-xl border border-line bg-panel">
                                            {group.settings.map(([name, does]) => (
                                                <div
                                                    key={name}
                                                    className="grid gap-0.5 px-3.5 py-2.5"
                                                >
                                                    <dt className="font-medium">{name}</dt>
                                                    <dd className="text-[13px] text-muted">
                                                        {does}
                                                    </dd>
                                                </div>
                                            ))}
                                        </dl>
                                    )}
                                </section>
                            ))}
                        </div>
                    </>
                )}
            </Popup>
        </>
    )
}
