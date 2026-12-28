import type { ChatFile, Entry } from "@kam/api"
import type { ReactNode } from "react"
import { buttonVariants, cn } from "@kam/ui"
import { chatFileURL } from "../../../../shared/api/hooks/pilotFiles"
import { CopyText } from "../../../../shared/components/linked"
import { Markdown } from "../../../../shared/editor/Markdown"
import { pilotMarkdown } from "../../../../shared/editor/pilotText"
import type { Piece } from "../../pilotAnswer"
import { PilotFile } from "../../PilotFile"
import { endings, Steps } from "../../PilotSteps"
import { Suggestions } from "../../PilotSuggestions"
import { RateAnswer } from "../../RateAnswer"
import { dollars, tokens } from "../../../settings/components/PilotSettings/providers"
import { Choices } from "./Choices"
import { noteClass, pulseClass } from "./classes"
import { Thoughts } from "./Thoughts"
import { WebSources } from "./WebSources"

const answerClass = cn(
    "grid grid-cols-[minmax(0,1fr)] justify-items-start gap-2.5 text-sm [&_.kam-prose]:w-full",
)

/** How long an answer took, such as 4.1 s or 2 min 5 s. */
const took = (ms: number) => {
    const seconds = ms / 1000
    if (seconds < 60) return seconds.toFixed(1) + " s"
    return Math.floor(seconds / 60) + " min " + Math.round(seconds % 60) + " s"
}

export function Question({
    text,
    files,
    chat,
}: {
    text?: string
    files?: ChatFile[]
    chat?: string
}) {
    return (
        <div className="grid max-w-[85%] justify-items-end gap-1.5 justify-self-end">
            {chat && !!files?.length && (
                <ul className="flex flex-wrap justify-end gap-2" aria-label="Files">
                    {files.map((file) => (
                        <li
                            key={file.id}
                            className="max-w-60 rounded-lg border border-line p-1.5 text-[13px]"
                        >
                            <a href={chatFileURL(chat, file.id)} download={file.name}>
                                <PilotFile
                                    name={file.name}
                                    mediaType={file.mediaType}
                                    size={file.size}
                                    src={chatFileURL(chat, file.id)}
                                />
                            </a>
                        </li>
                    ))}
                </ul>
            )}
            <div className="rounded-[14px_14px_4px_14px] bg-muted px-3.25 py-2.25 text-sm/normal wrap-anywhere whitespace-pre-wrap">
                {text}
            </div>
        </div>
    )
}

export function AnswerBody({
    parts,
    workspace,
    chat,
}: {
    parts: Piece[]
    workspace: string
    chat: string
}) {
    const blocks: ReactNode[] = []
    // Every action of the answer is in one plan, shown where the first of them was made.
    const calls = parts.flatMap((part) => (part.step?.suggests ? [part.step.id] : []))
    for (let i = 0; i < parts.length; i++) {
        const steps = []
        const thoughts = []
        const from = i
        // It often thinks between lookups. One fold for all of that keeps the answer readable.
        for (; i < parts.length; i++) {
            const { step: done, thought } = parts[i]
            if (thought) thoughts.push(parts[i])
            else if (done?.choices) continue
            else if (done && !done.suggests) steps.push(done)
            else break
        }
        if (thoughts.length) blocks.push(<Thoughts key={from + "t"} pieces={thoughts} />)
        if (steps.length) blocks.push(<Steps key={from + "s"} steps={steps} />)
        const step = parts[i]?.step
        if (step && step.id === calls[0])
            blocks.push(
                <Suggestions key={step.id} workspace={workspace} chat={chat} calls={calls} />,
            )
        if (i < parts.length && parts[i].text)
            blocks.push(<Markdown key={i} text={parts[i].text!} pilot />)
    }
    const read = [
        ...new Set(
            parts.flatMap((part) =>
                part.step?.repository && !part.step.failed ? [part.step.repository] : [],
            ),
        ),
    ]
    if (read.length)
        blocks.push(
            <p key="read" className={noteClass}>
                Read code in {read.join(", ")}
            </p>,
        )
    blocks.push(<WebSources key="web" parts={parts} />)
    return blocks
}

export function Working({ label }: { label: string }) {
    return (
        <p role="status" className={pulseClass}>
            <span className="sr-only">{label}</span>
        </p>
    )
}

export function LiveAnswer({ children }: { children: ReactNode }) {
    return (
        <article className={answerClass} aria-label="Answer from Pilot" aria-busy="true">
            {children}
        </article>
    )
}

export function Answer({
    entry,
    workspace,
    chat,
    retry,
    proceed,
    choose,
    busy,
}: {
    entry: Entry
    workspace: string
    chat: string
    retry?: ReactNode
    proceed?: ReactNode
    /** Sends a choice Pilot offered as the reply; only the latest answer has it. */
    choose?: (choice: string) => void
    busy?: boolean
}) {
    return (
        <article className={answerClass} aria-label="Answer from Pilot">
            <AnswerBody parts={entry.parts} workspace={workspace} chat={chat} />
            <Choices parts={entry.parts} choose={choose} busy={busy} />
            {entry.ending && (
                <p className={noteClass}>
                    {endings[entry.ending]} {proceed} {retry}
                </p>
            )}
            {entry.parts.some((part) => part.text) && (
                <div className="flex w-full flex-wrap items-center gap-1">
                    <CopyText
                        label="Copy answer"
                        className={buttonVariants({ variant: "ghost", size: "icon-sm" })}
                        text={() =>
                            pilotMarkdown(
                                entry.parts
                                    .map((part) => part.text)
                                    .filter(Boolean)
                                    .join("\n\n"),
                            )
                        }
                    />
                    {entry.id && (
                        <RateAnswer
                            key={entry.id}
                            chat={chat}
                            answer={entry.id}
                            rating={entry.rating}
                        />
                    )}
                    {entry.used && (
                        <span className="ml-auto text-xs text-muted">
                            {entry.used.model} · {tokens(entry.used.tokens)} ·{" "}
                            {dollars(entry.used.cost)} · {took(entry.used.durationMs)}
                        </span>
                    )}
                </div>
            )}
        </article>
    )
}

/** Where the chat was summarised: the model reads the summary in place of the messages above it. */
export function SummaryMarker({ text }: { text?: string }) {
    return (
        <details className="rounded-lg border border-dashed px-3 py-2 text-sm text-muted">
            <summary className="cursor-pointer">
                Summarised here. Pilot now reads this summary instead of the messages above.
            </summary>
            <div className="mt-2 text-foreground">
                <Markdown text={text ?? ""} pilot />
            </div>
        </details>
    )
}
