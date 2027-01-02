import { ChevronDown, ChevronRight } from "@kam/ui/icons"
import { entryLook, foldLook, repliesLook } from "./styles"
import { useEffect } from "react"
import { PilotPrivateAnswer } from "../../../pilot/PilotReply"
import type { ItemOutbox } from "../../hooks/useCommentOutbox"
import { isEntry, type Thread } from "../../hooks/useItemPanelHistory"
import { DeletedComment } from "./DeletedComment"
import { usePanel } from "./context"
import { HistoryEntry } from "./HistoryEntry"
import { WaitingComment } from "./WaitingComment"

const shownReplies = 3

/** Pilot's answer that only the person who asked sees, under their question. */
export function Privately({ question }: { question: number }) {
    const { history } = usePanel()
    const reply = history.mineOnly(question)
    return reply ? <PilotPrivateAnswer reply={reply} /> : null
}

/** Threads with a reply that is not sent, or is written again, which are on an older page or gone. */
export function awayThreads(threads: Thread[], { waiting, editing }: ItemOutbox) {
    const answered = [...waiting, ...(editing ? [editing] : [])].flatMap((one) => one.thread ?? [])
    return [...new Set(answered)].filter((id) => threads.every((thread) => thread.id !== id))
}

export function AwayReplies({ thread }: { thread: number }) {
    return (
        <li className={entryLook}>
            <div className="min-w-0 flex-1">
                <p className="text-sm text-ink-faint">Reply to an earlier comment</p>
                <div className={repliesLook}>
                    <WaitingReplies thread={thread} />
                </div>
            </div>
        </li>
    )
}

function WaitingReplies({ thread }: { thread: number }) {
    const waiting = usePanel().outbox.waiting.filter((one) => one.thread === thread)
    if (!waiting.length) return null
    return (
        <ol>
            {waiting.map((one) => (
                <WaitingComment key={one.localId} comment={one} />
            ))}
        </ol>
    )
}

export function Conversation({ thread: { id: thread, first, gone, replies } }: { thread: Thread }) {
    const { linked, history, commenting, unreadComments, outbox } = usePanel()
    const { openThreads } = commenting
    const long = replies.length > shownReplies + 1
    const asked = replies.some((one) => "comment-" + one.id === linked)
    const folded = long && !asked && !openThreads.has(thread)
    const shown = folded ? replies.slice(-shownReplies) : replies
    // An unread reply could not be read in a folded thread. It stays open once the reply is read.
    const missed = folded && replies.some((one) => unreadComments.includes(one.id))
    useEffect(() => {
        if (missed) commenting.openThread(thread)
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [missed, thread])
    const waiting = outbox.waiting.some((one) => one.thread === thread)
    const below = (replies.length > 0 || waiting || (first && history.mineOnly(first.id))) && (
        <div className={repliesLook}>
            {long && !asked && (
                <button
                    className={foldLook}
                    aria-expanded={!folded}
                    onClick={() => commenting.toggleThread(thread)}
                >
                    {folded ? <ChevronRight size={14} /> : <ChevronDown size={14} />}
                    {folded
                        ? "Show " + (replies.length - shownReplies) + " earlier replies"
                        : "Show fewer replies"}
                </button>
            )}
            {(shown.length > 0 || first) && (
                <ol>
                    {first && <Privately question={first.id} />}
                    {shown.map((one) =>
                        isEntry(one) ? (
                            [
                                <HistoryEntry key={one.id} entry={one} />,
                                <Privately key={"private-" + one.id} question={one.id} />,
                            ]
                        ) : (
                            <DeletedComment key={one.id} comment={one} />
                        ),
                    )}
                </ol>
            )}
            <WaitingReplies thread={thread} />
        </div>
    )
    if (first) return <HistoryEntry entry={first} below={below} />
    if (gone) return <DeletedComment comment={gone} below={below} />
    return (
        <li className={entryLook}>
            <div className="min-w-0 flex-1">
                <p className="text-sm text-ink-faint">This comment was deleted.</p>
                {below}
            </div>
        </li>
    )
}
