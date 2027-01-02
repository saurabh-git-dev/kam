import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle, cn } from "@kam/ui"
import { Lock } from "@kam/ui/icons"
import { LoadingMessages } from "../../../../shared/components/LoadingPages"
import type { PilotChat } from "../../hooks/usePilotChat"
import { Research } from "../../Research"
import { ChatStart } from "./ChatStart"
import { noteClass } from "./classes"
import { Answer, AnswerBody, LiveAnswer, Question, SummaryMarker, Working } from "./Message"
import { Scope } from "./Scope"
import { SubResult } from "../Subs/SubResult"
import { Thinking, timeOf } from "./Thoughts"

export const columnClass = cn("mx-auto w-full max-w-195 p-5 max-md:p-3.5")

function Opening({ chat, ask }: { chat: PilotChat; ask: (idea: string) => void }) {
    const { id, about, start } = chat.place
    const { ai, send } = chat
    if (id && chat.chat.isPending) return <LoadingMessages />
    if (id && chat.chat.error) return <p role="alert">This chat is not available.</p>
    if (chat.chat.data?.locked)
        return (
            <Empty>
                <EmptyHeader>
                    <EmptyMedia variant="icon">
                        <Lock />
                    </EmptyMedia>
                    <EmptyTitle role="heading" aria-level={2}>
                        This chat is locked
                    </EmptyTitle>
                    <EmptyDescription>
                        It contains work from a project you can no longer open. It opens again if
                        you get access back.
                    </EmptyDescription>
                </EmptyHeader>
            </Empty>
        )
    if (id) return null
    if (start)
        return (
            <Research
                kind={start}
                item={about}
                projects={chat.fresh}
                scope={
                    <Scope
                        value={chat.fresh}
                        projects={chat.projects}
                        readOnly={chat.freshReadOnly}
                        setReadOnly={chat.setFreshReadOnly}
                        change={chat.setFresh}
                    />
                }
                off={!!ai.data && !ai.data.enabled}
                busy={send.isPending || !ai.data}
                problem={send.error?.message}
                start={(body) => send.mutate(body)}
            />
        )
    return <ChatStart item={chat.item} enabled={ai.data?.enabled} busy={send.isPending} ask={ask} />
}

/** The summary of what the model thinks at this moment. Progress shows it, and it folds once the model goes on. */
function thinkingNow({ parts, thinkingSince }: NonNullable<PilotChat["answer"]>) {
    const last = parts.at(-1)
    return thinkingSince && last?.thought && last.took === undefined ? last : undefined
}

function Progress({ answer }: { answer: NonNullable<PilotChat["answer"]> }) {
    // A lookup that runs shows that itself.
    if (answer.parts.at(-1)?.step?.running) return null
    if (answer.stopping) return <Working label="Stopping" />
    if (answer.thinkingSince) {
        // Counts on after a lookup, as the fold does.
        const earlier = timeOf(
            answer.parts.slice(answer.parts.findLastIndex((part) => part.text) + 1),
        )
        return (
            <Thinking
                since={answer.thinkingSince - earlier}
                thought={thinkingNow(answer)?.thought}
            />
        )
    }
    return <Working label="Pilot is working" />
}

export function Thread({ chat, ask }: { chat: PilotChat; ask: (idea: string) => void }) {
    const { workspace, answer, send } = chat
    const id = chat.place.id!
    const latest = chat.entries.at(-1)
    const retry = (
        <button
            type="button"
            className="underline"
            disabled={send.isPending}
            onClick={() => send.mutate({ retry: true })}
        >
            Try again
        </button>
    )
    return (
        <div
            className="min-h-0 flex-1 overflow-y-auto"
            ref={chat.thread}
            onScroll={(event) => chat.follow(event.currentTarget)}
        >
            <div className={columnClass + " grid grid-cols-[minmax(0,1fr)] gap-5"}>
                <Opening chat={chat} ask={ask} />
                {chat.visible.map((entry, i) =>
                    entry.role === "summary" ? (
                        <SummaryMarker key={i} text={entry.parts[0]?.text} />
                    ) : entry.role === "user" ? (
                        <Question
                            key={i}
                            text={entry.parts[0]?.text}
                            files={entry.files}
                            chat={id}
                        />
                    ) : entry.sub ? (
                        <SubResult key={i} entry={entry} />
                    ) : (
                        <Answer
                            key={i}
                            entry={entry}
                            workspace={workspace}
                            chat={id}
                            place={chat.chat.data?.place}
                            retry={entry === latest && !answer && retry}
                            choose={entry === latest && !answer && !chat.working ? ask : undefined}
                            busy={send.isPending}
                            proceed={
                                entry === latest &&
                                !answer &&
                                entry.ending === "cut_off" &&
                                entry.parts.length > 0 && (
                                    <button
                                        type="button"
                                        className="underline"
                                        disabled={send.isPending}
                                        onClick={() => send.mutate({ continue: true })}
                                    >
                                        Continue
                                    </button>
                                )
                            }
                        />
                    ),
                )}
                {chat.working && (
                    <LiveAnswer>
                        <Working label="Pilot is working" />
                        <p className="text-xs text-ink-faint">
                            Pilot is still working on this. You can close this page and come back
                            later.
                        </p>
                    </LiveAnswer>
                )}
                {chat.unfinished && (
                    <p className={noteClass}>
                        {chat.unfinished === "interrupted"
                            ? "This was interrupted before it was finished."
                            : "Pilot could not finish this answer."}{" "}
                        {retry}
                    </p>
                )}
                {chat.asking && <Question text={chat.asking} />}
                {answer && (
                    <LiveAnswer>
                        <AnswerBody
                            parts={thinkingNow(answer) ? answer.parts.slice(0, -1) : answer.parts}
                            workspace={workspace}
                            chat={id}
                        />
                        <Progress answer={answer} />
                    </LiveAnswer>
                )}
                {chat.waiting.map((entry, i) => (
                    <Question
                        key={"waiting" + i}
                        text={entry.parts[0]?.text}
                        files={entry.files}
                        chat={id}
                        waiting
                    />
                ))}
            </div>
        </div>
    )
}
