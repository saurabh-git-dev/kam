import type { Entry, SessionFile } from "@kam/api"
import { useState, type ReactNode } from "react"
import { buttonVariants, cn } from "@kam/ui"
import { sessionFileURL } from "../../../../shared/api/hooks/pilotFiles"
import { CopyText } from "../../../../shared/components/CopyLink"
import { productName } from "../../../../shared/lib/product"
import { Markdown } from "../../../../shared/editor/Markdown"
import { pilotMarkdown } from "../../../../shared/editor/pilotText"
import type { Piece } from "../../pilotAnswer"
import { PilotFile, PilotFileViewer } from "../../PilotFile"
import { endings, Steps } from "../../PilotSteps"
import { useSubsContext } from "../Subs/context"
import { SubBlock } from "../Subs/SubBlock"
import { AdviceCard } from "../Subs/SubCard"
import { blocksOf } from "./answerBlocks"
import { Lookups } from "./Lookups"
import { Suggestions } from "../../SessionSuggestions"
import { RateAnswer } from "../../RateAnswer"
import { AnswerInfo } from "./AnswerInfo"
import { Choices } from "./Choices"
import { noteClass, pulseClass } from "./classes"
import { Thoughts } from "./Thoughts"
import { WebSources } from "./WebSources"
import { LivelyMark, useLively } from "../../../../shared/lively/LivelyMark"

const answerClass = cn(
    "grid grid-cols-[minmax(0,1fr)] justify-items-start gap-2.5 text-sm [&_.kam-prose]:w-full",
)

export function Question({
    text,
    files,
    chat,
    waiting,
}: {
    text?: string
    files?: SessionFile[]
    chat?: string
    /** No answer has taken it yet. */
    waiting?: boolean
}) {
    const [viewed, setViewed] = useState(-1)
    const stored = chat
        ? (files ?? [])
              .filter((file) => !file.missing)
              .map((file) => ({ ...file, src: sessionFileURL(chat, file.id) }))
        : []
    return (
        <div className="grid max-w-[85%] justify-items-end gap-1.5 justify-self-end">
            {chat && !!files?.length && (
                <ul className="flex flex-wrap justify-end gap-2" aria-label="Files">
                    {files.map((file, at) => (
                        <li
                            key={at}
                            className="flex max-w-60 rounded-lg border border-line p-1.5 text-[13px]"
                        >
                            {file.missing ? (
                                <span className="grid text-ink-faint" title={file.name}>
                                    <span className="truncate">{file.name}</span>
                                    <small>Not in {productName}</small>
                                </span>
                            ) : (
                                <PilotFile
                                    name={file.name}
                                    mediaType={file.mediaType}
                                    size={file.size}
                                    src={sessionFileURL(chat, file.id)}
                                    download
                                    open={() =>
                                        setViewed(stored.findIndex((one) => one.id === file.id))
                                    }
                                />
                            )}
                        </li>
                    ))}
                </ul>
            )}
            {viewed >= 0 && <PilotFileViewer files={stored} at={viewed} show={setViewed} />}
            <div className="rounded-[14px_14px_4px_14px] bg-hover px-3.25 py-2.25 text-sm/normal wrap-anywhere whitespace-pre-wrap">
                {text}
            </div>
            {waiting && <small className="text-ink-faint">Waits for Pilot</small>}
        </div>
    )
}

export function AnswerBody({
    parts,
    workspace,
    chat,
    finished = false,
}: {
    parts: Piece[]
    workspace: string
    chat: string
    /** A saved answer, whose lookups fold behind one line. */
    finished?: boolean
}) {
    const context = useSubsContext()
    const calls = parts.flatMap((part) => (part.step?.suggests ? [part.step.id] : []))
    const blocks: ReactNode[] = blocksOf(parts, finished).map((block) => {
        switch (block.kind) {
            case "thoughts":
                return <Thoughts key={block.key} pieces={block.pieces} />
            case "steps":
                return <Steps key={block.key} steps={block.steps} />
            case "lookups":
                return <Lookups key={block.key} steps={block.steps} thoughts={block.thoughts} />
            case "subs":
                return <SubBlock key={block.key} ids={block.ids} collectors={block.collectors} />
            case "advice":
                return (
                    <AdviceCard
                        key={block.key}
                        advice={block.step.advice!}
                        running={block.step.running}
                        failed={block.step.failed}
                        open={() => context?.advise(block.step.advice!)}
                    />
                )
            case "plan":
                return (
                    <Suggestions key={block.key} workspace={workspace} chat={chat} calls={calls} />
                )
            case "text":
                return <Markdown key={block.key} text={block.text} pilot />
        }
    })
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
    const lively = useLively().on
    const pulse = (
        <p role="status" className={pulseClass}>
            <span className="sr-only">{label}</span>
        </p>
    )
    // Stopping keeps the plain dot; waiting for Pilot's first words shows the mark thinking.
    if (label === "Stopping" || !lively) return pulse
    return (
        <p role="status" className="h-5.5">
            <LivelyMark size={22} loop="think" />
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
    place = "Pilot chat",
    retry,
    proceed,
    choose,
    busy,
}: {
    entry: Entry
    workspace: string
    chat: string
    /** Where the session is, such as Pilot chat or Slack. */
    place?: string
    retry?: ReactNode
    proceed?: ReactNode
    /** Sends a choice Pilot offered as the reply; only the latest answer has it. */
    choose?: (choice: string) => void
    busy?: boolean
}) {
    return (
        <article className={answerClass} aria-label="Answer from Pilot">
            <AnswerBody parts={entry.parts} workspace={workspace} chat={chat} finished />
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
                    <AnswerInfo
                        used={entry.used ?? undefined}
                        place={place}
                        failed={entry.ending === "failed"}
                    />
                </div>
            )}
        </article>
    )
}

/** Where the chat was summarised: the model reads the summary in place of the messages above it. */
export function SummaryMarker({ text }: { text?: string }) {
    return (
        <details className="rounded-lg border border-dashed px-3 py-2 text-sm text-ink-faint">
            <summary className="cursor-pointer">
                Summarised here. Pilot now reads this summary instead of the messages above.
            </summary>
            <div className="mt-2 text-ink">
                <Markdown text={text ?? ""} pilot />
            </div>
        </details>
    )
}
