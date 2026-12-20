import { ChevronRight } from "@kam/ui/icons"
import type { RefObject } from "react"
import { feedLook, foldLook, repliesLook } from "./styles"
import { useDrawnCount } from "../../../../shared/lib/drawnCount"
import { DevelopmentActivity } from "../../DevelopmentLinks"
import { CommentEvent, commentFields } from "./CommentEvent"
import { Comments, Privately } from "./Comments"
import { DescriptionEvent } from "./DescriptionEvent"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { usePanel } from "./context"
import { HistoryEntry } from "./HistoryEntry"
import { tabId } from "./Tabs"

/** The Comments or the Activity tab: a list that scrolls, read as the person scrolls it. */
export function Feed({
    feed,
    linkGone,
}: {
    feed: RefObject<HTMLDivElement | null>
    linkGone: boolean
}) {
    const { current, history, readComments } = usePanel()
    return (
        <div
            className={feedLook}
            ref={feed}
            onScroll={() => readComments()}
            tabIndex={-1}
            role="tabpanel"
            id={"panel-" + tabId(current)}
            aria-labelledby={tabId(current)}
        >
            <p className="mb-4 text-xs text-muted">
                {current === "Activity"
                    ? "Timeline · Newest first"
                    : history.reading.pending
                      ? "Loading comments…"
                      : history.threads.length
                        ? "Item comments"
                        : "No comments yet"}
            </p>
            <ErrorText error={history.reading.error} />
            {linkGone && current === "Comments" && (
                <p role="status" className="mb-4 text-sm">
                    The comment this link points to was deleted.
                </p>
            )}
            <ol>
                {current === "Comments" && <Comments feed={feed} />}
                {current === "Activity" && <Activity feed={feed} />}
            </ol>
        </div>
    )
}

/** Every change and comment, newest first, with the code host's events between them; older ones as they come near. */
export function Activity({ feed }: { feed?: RefObject<HTMLDivElement | null> }) {
    const { history } = usePanel()
    const { timeline } = history
    const { drawn, end, drawAll } = useDrawnCount(timeline.length, {
        first: 30,
        more: 30,
        root: feed,
    })
    const entries = timeline.slice(0, drawn).map((h) =>
        "linked" in h ? (
            <DevelopmentActivity key={"github-" + h.id} event={h} />
        ) : commentFields.has(h.field) ? (
            <CommentEvent key={h.id} entry={h} />
        ) : h.field === "description" ? (
            <DescriptionEvent key={h.id} entry={h} />
        ) : (
            <HistoryEntry
                key={h.id}
                entry={h}
                below={
                    history.mineOnly(h.id) && (
                        <div className={repliesLook}>
                            <ol>
                                <Privately question={h.id} />
                            </ol>
                        </div>
                    )
                }
            />
        ),
    )
    const { more, loadingMore, loadMore } = history.reading
    return [
        ...entries,
        (drawn < timeline.length || more) && (
            <li key="earlier" ref={drawn < timeline.length ? end : undefined}>
                <button
                    className={foldLook}
                    disabled={loadingMore}
                    onClick={drawn < timeline.length ? drawAll : loadMore}
                >
                    <ChevronRight size={14} />
                    {loadingMore ? "Loading earlier activity…" : "Show earlier activity"}
                </button>
            </li>
        ),
    ]
}
