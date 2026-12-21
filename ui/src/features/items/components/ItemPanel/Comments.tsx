import { ArrowUp, ChevronDown, ChevronRight } from "@kam/ui/icons"
import { entryLook, foldLook, repliesLook } from "./styles"
import { useMutation } from "@tanstack/react-query"
import { useEffect, type RefObject } from "react"
import { commentOptions } from "../../../../shared/api/hooks/items"
import { FileForm } from "../../../../shared/editor/FileForm"
import { useDrawnCount } from "../../../../shared/lib/drawnCount"
import { PilotPrivateAnswer } from "../../../pilot/PilotReply"
import { isEntry, type Thread } from "../../hooks/useItemPanelHistory"
import { DeletedComment } from "./DeletedComment"
import { usePanel } from "./context"
import { HistoryEntry } from "./HistoryEntry"

// How many replies stay visible under a comment when there are many.
const shownReplies = 3
// How many comments are drawn at first, and how many more each time the reader scrolls up toward them.
const batch = 30

/** Pilot's answer that only the person who asked sees, under their question. */
export function Privately({ question }: { question: number }) {
    const { history } = usePanel()
    const reply = history.mineOnly(question)
    return reply ? <PilotPrivateAnswer reply={reply} /> : null
}

/**
 * The Comments tab's list: each comment with its replies, long threads folded. The newest are drawn first and earlier
 * ones as the reader scrolls up to them; a comment a link points to, or the first unread one, is drawn at once.
 */
export function Comments({ feed }: { feed?: RefObject<HTMLDivElement | null> }) {
    const { history, linked, unreadComments } = usePanel()
    const { threads } = history
    const wanted = (one: number) => "comment-" + one === linked || unreadComments.includes(one)
    const from = threads.findIndex((t) => wanted(t.id) || t.replies.some((one) => wanted(one.id)))
    const { drawn, end, drawAll } = useDrawnCount(threads.length, {
        first: batch,
        more: batch,
        root: feed,
        atLeast: from < 0 ? 0 : threads.length - from,
        fromEnd: true,
    })
    const { more, loadingMore, loadMore } = history.reading
    return [
        (drawn < threads.length || more) && (
            <li key="earlier" ref={drawn < threads.length ? end : undefined}>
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
        ...threads
            .slice(threads.length - drawn)
            .map((thread) => <Conversation key={thread.id} thread={thread} />),
    ]
}

function Conversation({ thread: { id: thread, first, gone, replies } }: { thread: Thread }) {
    const { linked, canComment, history, commenting, unreadComments } = usePanel()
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
        replying !== null && (replying === thread || replies.some((one) => one.id === replying))
    const below = (replies.length > 0 || answering || (first && history.mineOnly(first.id))) && (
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
            {answering && canComment && <ReplyForm key={replying} thread={thread} />}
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

function ReplyForm({ thread }: { thread: number }) {
    const { url, detail, drafts, people, refresh, commenting, revealNewest } = usePanel()
    const comment = useMutation(commentOptions(url))
    const { replying } = commenting
    return (
        <FileForm
            itemURL={url}
            canAttach={!!detail?.attachmentsEnabled}
            available={detail?.attachments}
            draft={drafts + "reply:" + replying}
            label="Reply"
            rows={3}
            required
            autoFocus
            people={people}
            submit="Reply"
            save={async (body, files) => {
                await comment.mutateAsync({ body, files, replyTo: replying }).catch((problem) => {
                    throw new Error(
                        "Could not post the reply. The comment may be gone. Reload and try again.",
                        { cause: problem },
                    )
                })
                // The form closes once the reply is read back, which then shows in its thread.
                await refresh()
                commenting.setReplying(null)
                commenting.openThread(thread)
                revealNewest()
            }}
            cancel={() => commenting.setReplying(null)}
        />
    )
}

/** Where a new comment is written, below the list. It starts empty again after each comment. */
export function Composer({ added, hidden }: { added: () => void; hidden: boolean }) {
    const { url, detail, drafts, people, refresh, setTab } = usePanel()
    const comment = useMutation(commentOptions(url))
    return (
        <FileForm
            className="row-3 max-h-[80dvh] overflow-auto border-t border-line px-4 py-3 data-dragging:outline-2 data-dragging:-outline-offset-4 data-dragging:outline-primary data-dragging:outline-dashed [&_.format-bar_button]:p-1 [&_.kam-editor_.format-bar]:gap-px [&_.kam-editor_.tiptap]:max-h-[18dvh] [&_.kam-editor:is(:focus-within,:has(.block-options))]:overflow-visible [&>div+div]:mt-2"
            hidden={hidden}
            itemURL={url}
            canAttach={!!detail?.attachmentsEnabled}
            available={detail?.attachments}
            draft={drafts + "new"}
            label="Comment"
            // A big screen has room for one more line.
            rows={matchMedia("(min-width: 1280px)").matches ? 4 : 3}
            required
            people={people}
            submit={
                <>
                    <ArrowUp size={14} />
                    Comment
                </>
            }
            save={async (body, files) => {
                await comment.mutateAsync({ body, files }).catch((problem) => {
                    throw new Error("Could not post the comment. Check your project access.", {
                        cause: problem,
                    })
                })
                // The form clears once the comment is read back, and the list then shows it at the bottom.
                await refresh()
                setTab("Comments")
                added()
            }}
        />
    )
}
