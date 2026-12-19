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

const answerClass = cn(
    "grid grid-cols-[minmax(0,1fr)] justify-items-start gap-2.5 text-sm [&_.kam-prose]:w-full",
)
export const noteClass = cn("text-[13px] text-muted")

/** A question the person asked, with the files they added to it. */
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

/** Pilot's answer: text, the lookups it made in between, and the changes it suggests. */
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
    for (let i = 0; i < parts.length; i++) {
        const steps = []
        const from = i
        for (; i < parts.length && parts[i].step && !parts[i].step!.suggests; i++)
            steps.push(parts[i].step!)
        if (steps.length) blocks.push(<Steps key={from + "s"} steps={steps} />)
        const step = parts[i]?.step
        if (step)
            blocks.push(
                <Suggestions key={step.id} workspace={workspace} chat={chat} request={step.id} />,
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
    return blocks
}

/** The dot that pulses while Pilot works. */
export function Thinking({ label }: { label: string }) {
    return (
        <p
            role="status"
            className="before:block before:size-2.25 before:animate-pulse before:rounded-full before:bg-(--link) before:content-[''] motion-reduce:before:animate-none"
        >
            <span className="sr-only">{label}</span>
        </p>
    )
}

/** An answer that is still being written, here or without this page. */
export function LiveAnswer({ children }: { children: ReactNode }) {
    return (
        <article className={answerClass} aria-label="Answer from Pilot" aria-busy="true">
            {children}
        </article>
    )
}

/** A saved answer, with how it ended, and copying and rating it. `retry` is there for the chat's last answer. */
export function Answer({
    entry,
    workspace,
    chat,
    retry,
}: {
    entry: Entry
    workspace: string
    chat: string
    retry?: ReactNode
}) {
    return (
        <article className={answerClass} aria-label="Answer from Pilot">
            <AnswerBody parts={entry.parts} workspace={workspace} chat={chat} />
            {entry.ending && (
                <p className={noteClass}>
                    {endings[entry.ending]} {retry}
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
                </div>
            )}
        </article>
    )
}
