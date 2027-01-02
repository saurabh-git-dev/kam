import type { Entry, SessionFacts, ShowSessionAnswer } from "@kam/api"
import { useState, type ReactNode } from "react"
import { AppLink } from "../../../../../shared/components/AppLink"
import { Markdown } from "../../../../../shared/editor/Markdown"
import { fullText, timeText } from "../../../../../shared/lib/dates"
import { dollars, tokens } from "../../../../settings/components/PilotSettings/providers"
import { chatTitle } from "../../../chatTitle"
import { PilotFold, StepList } from "../../../PilotSteps"
import { stepsTitle } from "../../Chat/answerBlocks"
import { ranFor } from "../states"
import { chatAddress } from "../../../../../shared/lib/chatAddress"

const headingClass = "text-xs font-semibold tracking-wide text-ink-faint uppercase"

function Section({ title, children }: { title: string; children: ReactNode }) {
    return (
        <section className="grid grid-cols-[minmax(0,1fr)] gap-1.5">
            <h3 className={headingClass}>{title}</h3>
            {children}
        </section>
    )
}

/** The model, when it started, how long it ran and what it used, in one line. */
export function Facts({
    about,
    parent,
}: {
    about: SessionFacts
    parent?: ShowSessionAnswer["parent"]
}) {
    const facts = [
        [about.model, about.role].filter(Boolean).join(" · "),
        "started " + timeText(about.startedAt),
        ranFor(about),
        about.tokens > 0 && tokens(about.tokens) + " · " + dollars(about.cost),
    ].filter(Boolean)
    return (
        <div className="grid gap-0.5 text-[13px] text-ink-faint">
            <p title={fullText(about.startedAt)}>{facts.join(" · ")}</p>
            {parent && (
                <p className="truncate">
                    Parent:{" "}
                    <AppLink className="text-primary-text" href={chatAddress(parent.id)}>
                        {chatTitle(parent.title)}
                    </AppLink>
                </p>
            )}
        </div>
    )
}

/** What it was told to do, in full. A long task shows its start. */
function Task({ text }: { text: string }) {
    const [all, setAll] = useState(false)
    const long = text.length > 480 || text.split("\n").length > 6
    return (
        <Section title="Task">
            <p
                className={
                    "wrap-anywhere whitespace-pre-wrap " + (long && !all ? "line-clamp-6" : "")
                }
            >
                {text}
            </p>
            {long && (
                <button
                    type="button"
                    className="justify-self-start text-[13px] text-primary-text underline"
                    aria-expanded={all}
                    onClick={() => setAll(!all)}
                >
                    {all ? "Show less" : "Show all"}
                </button>
            )}
        </Section>
    )
}

/** Why there is no result, in plain words, and what the person can do. */
function reasonOf(about: SessionFacts, canRunAgain: boolean) {
    const others =
        about.kind === "collector" ? " Pilot answered with what the other collectors found." : ""
    const next = canRunAgain ? " Run it again, or ask Pilot for a narrower task." : others
    const notes = about.notes ? " Its notes are below." : ""
    switch (about.state) {
        case "empty":
            return "It looked things up and then wrote nothing." + notes + next
        case "timed_out":
            return "Its time ran out before it had an answer." + notes + next
        case "interrupted":
            return "It stopped when the app restarted, and did not start again." + next
        case "failed":
            return (about.failure || "It could not finish.") + notes + next
        case "stopped":
            return "It was stopped before it had an answer." + notes
        default:
            return ""
    }
}

const answers = (entries: Entry[]) => entries.filter((entry) => entry.role === "assistant")

export function Body({ chat, canRunAgain }: { chat: ShowSessionAnswer; canRunAgain: boolean }) {
    const { about } = chat
    const written = answers(chat.messages)
    const result = written
        .at(-1)
        ?.parts.flatMap((part) => (part.text ? [part.text] : []))
        .join("\n\n")
    const steps = written.flatMap((entry) =>
        entry.parts.flatMap((part) => (part.step ? [part.step] : [])),
    )
    // The first message is the task; what the person or Pilot told it later follows.
    const told = chat.messages.filter((entry) => entry.role === "user").slice(1)
    const reason = result ? "" : reasonOf(about, canRunAgain)
    return (
        <>
            {/* A collector's title is its question; what it was told besides is the same for every collector. */}
            {chat.task && about.kind !== "collector" && <Task text={chat.task} />}
            {result && (
                <Section title={about.state === "done" ? "Result" : "What it had"}>
                    <Markdown text={result} pilot />
                </Section>
            )}
            {reason && (
                <p role="status" className="rounded-lg bg-hover px-3 py-2">
                    {reason}
                </p>
            )}
            {chat.notes.length > 0 && (
                <Section title={`Notes (${chat.notes.length})`}>
                    <ul className="grid list-disc gap-1 pl-4.5">
                        {chat.notes.map((note, i) => (
                            <li key={i} className="wrap-anywhere whitespace-pre-wrap">
                                {note}
                            </li>
                        ))}
                    </ul>
                </Section>
            )}
            {steps.length > 0 && (
                <Section title="Steps">
                    {about.state === "working" ? (
                        <StepList steps={steps} />
                    ) : (
                        <PilotFold title={stepsTitle(steps)}>
                            <StepList steps={steps} />
                        </PilotFold>
                    )}
                </Section>
            )}
            {told.length > 0 && (
                <Section title="Instructions sent to it">
                    <ul className="grid gap-1">
                        {told.map((entry, i) => (
                            <li key={i} className="wrap-anywhere">
                                <span className="text-ink-faint">{timeText(entry.at)}</span>{" "}
                                {entry.parts[0]?.text}
                                {entry.waiting && <span className="text-ink-faint"> (waits)</span>}
                            </li>
                        ))}
                    </ul>
                </Section>
            )}
        </>
    )
}
