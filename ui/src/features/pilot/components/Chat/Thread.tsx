import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle, cn } from "@kam/ui"
import { Lock } from "@kam/ui/icons"
import { LoadingRows } from "../../../../shared/components/Loading"
import type { PilotChat } from "../../hooks/usePilotChat"
import { Research } from "../../Research"
import { ChatStart } from "./ChatStart"
import { Answer, AnswerBody, LiveAnswer, noteClass, Question, Thinking } from "./Message"
import { Scope } from "./Scope"

export const columnClass = cn("mx-auto w-full max-w-195 p-5 max-md:p-3.5")

/** What comes before the questions: loading, a locked chat, or how a new chat starts. */
function Opening({ chat, ask }: { chat: PilotChat; ask: (idea: string) => void }) {
    const { id, about, research } = chat.place
    const { ai, send } = chat
    if (id && chat.chat.isPending) return <LoadingRows label="Loading chat" rows={5} />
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
    if (research)
        return (
            <Research
                kind={research}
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

/** The questions and answers of a chat, following a new answer down as it is written. */
export function Thread({ chat, ask }: { chat: PilotChat; ask: (idea: string) => void }) {
    const { workspace, answer, send } = chat
    const id = chat.place.id!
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
                    entry.role === "user" ? (
                        <Question
                            key={i}
                            text={entry.parts[0]?.text}
                            files={entry.files}
                            chat={id}
                        />
                    ) : (
                        <Answer
                            key={i}
                            entry={entry}
                            workspace={workspace}
                            chat={id}
                            retry={i === chat.entries.length - 1 && !answer && retry}
                        />
                    ),
                )}
                {chat.working && (
                    <LiveAnswer>
                        <Thinking label="Pilot is working" />
                        <p className="text-xs text-muted">
                            Pilot is still working on this. You can close this page and come back
                            later.
                        </p>
                    </LiveAnswer>
                )}
                {chat.interrupted && (
                    <p className={noteClass}>
                        This was interrupted before it was finished. {retry}
                    </p>
                )}
                {chat.asking && <Question text={chat.asking} />}
                {answer && (
                    <LiveAnswer>
                        <AnswerBody parts={answer.parts} workspace={workspace} chat={id} />
                        {!answer.parts.at(-1)?.step?.running && (
                            <Thinking label={answer.stopping ? "Stopping" : "Pilot is working"} />
                        )}
                    </LiveAnswer>
                )}
            </div>
        </div>
    )
}
