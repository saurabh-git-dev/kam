import { ArrowUp, ChevronDown, ChevronRight } from "@kam/ui/icons"
import { entryLook, foldLook, repliesLook } from "./styles"
import { useEffect, useMemo, type RefObject } from "react"
import { DayLine } from "../../../../shared/components/DayLine"
import { FileForm } from "../../../../shared/editor/FileForm"
import { dayOf } from "../../../../shared/lib/dates"
import type { OutboxRecord } from "../../../../shared/lib/outbox"
import { useDrawnCount } from "../../../../shared/lib/drawnCount"
import { PilotPrivateAnswer } from "../../../pilot/PilotReply"
import type { ItemOutbox } from "../../hooks/useCommentOutbox"
import { isEntry, type ItemPanelHistory, type Thread } from "../../hooks/useItemPanelHistory"
import { useOlderComments } from "../../hooks/useOlderComments"
import { DeletedComment } from "./DeletedComment"
import { usePanel } from "./context"
import { HistoryEntry } from "./HistoryEntry"
import { WaitingComment, waitingLine } from "./WaitingComment"

const shownReplies = 3
const batch = 30

/** Pilot's answer that only the person who asked sees, under their question. */
export function Privately({ question }: { question: number }) {
    const { history } = usePanel()
    const reply = history.mineOnly(question)
    return reply ? <PilotPrivateAnswer reply={reply} /> : null
}

/** The newest are drawn first; what a link points to, the first unread one and what waits to be sent, at once. */
export function Comments({ feed }: { feed?: RefObject<HTMLDivElement | null> }) {
    const { history, linked, newFrom, unreadComments, outbox } = usePanel()
    const { threads } = history
    const wanted = (one: number) =>
        one === newFrom || "comment-" + one === linked || unreadComments.includes(one)
    const from = threads.findIndex(
        (t) =>
            wanted(t.id) ||
            t.replies.some((one) => wanted(one.id)) ||
            outbox.waiting.some((one) => one.thread === t.id),
    )
    const { drawn, end, drawAll } = useDrawnCount(threads.length, {
        first: batch,
        more: batch,
        root: feed,
        atLeast: from < 0 ? 0 : threads.length - from,
        fromEnd: true,
    })
    const { more, loadingMore, loadMore } = history.reading
    const older = useOlderComments(feed, history.reading, drawn >= threads.length)
    return [
        (drawn < threads.length || more) && (
            <li key="earlier" ref={drawn < threads.length ? end : older}>
                <button
                    className={foldLook}
                    disabled={loadingMore}
                    onClick={drawn < threads.length ? drawAll : loadMore}
                >
                    <ChevronRight size={14} />
                    {loadingMore ? "Loading earlier comments…" : "Show earlier comments"}
                </button>
            </li>
        ),
        ...threads.slice(threads.length - drawn).flatMap((thread, i, shown) => [
            (!i || dayOf(startedAt(thread)) !== dayOf(startedAt(shown[i - 1]))) && (
                <li key={"day-" + thread.id} data-day-line className="mb-4">
                    <DayLine at={startedAt(thread)} />
                </li>
            ),
            <Conversation key={thread.id} thread={thread} />,
        ]),
        ...awayThreads(threads, outbox).map((thread) => (
            <AwayReplies key={"away-" + thread} thread={thread} />
        )),
        ...outbox.waiting
            .filter((one) => one.thread === null)
            .map((one) => <WaitingComment key={one.localId} comment={one} />),
    ]
}

/** When the thread began. Of one whose first comment is gone for good, its first reply says. */
function startedAt({ first, gone, replies: [reply] }: Thread) {
    if (first) return first.at
    if (gone) return gone.createdAt
    return isEntry(reply) ? reply.at : reply.createdAt
}

/** Threads with a reply that is not sent, or is written again, which are on an older page or gone. */
function awayThreads(threads: Thread[], { waiting, editing }: ItemOutbox) {
    const answered = [...waiting, ...(editing ? [editing] : [])].flatMap((one) => one.thread ?? [])
    return [...new Set(answered)].filter((id) => threads.every((thread) => thread.id !== id))
}

function AwayReplies({ thread }: { thread: number }) {
    const { commenting, canComment, outbox } = usePanel()
    const { replying } = commenting
    return (
        <li className={entryLook}>
            <div className="min-w-0 flex-1">
                <p className="text-sm text-muted">Reply to an earlier comment</p>
                <div className={repliesLook}>
                    <WaitingReplies thread={thread} />
                    {canComment && replying !== null && outbox.editing?.replyTo === replying && (
                        <ReplyForm key={replying} replyTo={replying} thread={thread} />
                    )}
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

function Conversation({ thread: { id: thread, first, gone, replies } }: { thread: Thread }) {
    const { linked, canComment, history, commenting, unreadComments, outbox } = usePanel()
    const { replying, openThreads } = commenting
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
    const answering =
        replying !== null &&
        (replying === thread ||
            replies.some((one) => one.id === replying) ||
            (outbox.editing?.thread === thread && outbox.editing.replyTo === replying))
    const waiting = outbox.waiting.some((one) => one.thread === thread)
    const below = (replies.length > 0 ||
        answering ||
        waiting ||
        (first && history.mineOnly(first.id))) && (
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
            {answering && canComment && (
                <ReplyForm key={replying} replyTo={replying} thread={thread} />
            )}
        </div>
    )
    if (first) return <HistoryEntry entry={first} below={below} />
    if (gone) return <DeletedComment comment={gone} below={below} />
    return (
        <li className={entryLook}>
            <div className="min-w-0 flex-1">
                <p className="text-sm text-muted">This comment was deleted.</p>
                {below}
            </div>
        </li>
    )
}

/** The newest comment of the item, while it is known. */
function newestComment({ reading, commentIds }: ItemPanelHistory) {
    return reading.pending || reading.error ? null : Math.max(0, ...commentIds)
}

/** Lets go of the comment put back in a form once that form closes. */
function useMore(more: OutboxRecord | null) {
    const { stopEditing } = usePanel().outbox
    useEffect(() => {
        if (more) return () => stopEditing(more)
    }, [more, stopEditing])
    return useMemo(
        () => more && { ...more, files: more.attachments.map((one) => one.file) },
        [more],
    )
}

function ReplyForm({ replyTo, thread }: { replyTo: number; thread: number }) {
    const { url, detail, drafts, people, commenting, history, outbox } = usePanel()
    const more = useMore(outbox.editing?.replyTo === replyTo ? outbox.editing : null)
    return (
        <FileForm
            itemURL={url}
            canAttach={!!detail?.attachmentsEnabled}
            available={detail?.attachments}
            draft={drafts + "reply:" + replyTo}
            more={more ?? undefined}
            label="Reply"
            rows={3}
            required
            autoFocus
            people={people}
            submit="Reply"
            handOver={async (written) => {
                const sent = await outbox.write(written, newestComment(history), {
                    replyTo,
                    thread,
                })
                commenting.setReplying(null)
                commenting.openThread(thread)
                requestAnimationFrame(() =>
                    document
                        .getElementById(waitingLine(sent))
                        ?.scrollIntoView({ block: "nearest" }),
                )
            }}
            cancel={() => commenting.setReplying(null)}
        />
    )
}

export function Composer({ added, hidden }: { added: () => void; hidden: boolean }) {
    const { url, detail, drafts, people, setTab, history, outbox } = usePanel()
    const more = useMore(outbox.editing?.replyTo === null ? outbox.editing : null)
    return (
        <FileForm
            className="row-3 max-h-[80dvh] overflow-auto border-t border-line px-4 py-3 data-dragging:outline-2 data-dragging:-outline-offset-4 data-dragging:outline-primary data-dragging:outline-dashed [&_.format-bar_button]:p-1 [&_.kam-editor_.format-bar]:gap-px [&_.kam-editor_.tiptap]:max-h-[18dvh] [&_.kam-editor:is(:focus-within,:has(.block-options))]:overflow-visible [&>div+div]:mt-2"
            hidden={hidden}
            itemURL={url}
            canAttach={!!detail?.attachmentsEnabled}
            available={detail?.attachments}
            draft={drafts + "new"}
            more={more ?? undefined}
            label="Comment"
            rows={matchMedia("(min-width: 1280px)").matches ? 4 : 3}
            required
            people={people}
            submit={
                <>
                    <ArrowUp size={14} />
                    Comment
                </>
            }
            handOver={async (written) => {
                await outbox.write(written, newestComment(history))
                // The next composer opens empty.
                if (outbox.editing) outbox.stopEditing(outbox.editing)
                setTab("Comments")
                added()
            }}
        />
    )
}
