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

export function Feed({ feed }: { feed: RefObject<HTMLDivElement | null> }) {
    const { current, history, outbox } = usePanel()
    return (
        <div
            className={feedLook}
            ref={feed}
            tabIndex={-1}
            role="tabpanel"
            id={"panel-" + tabId(current)}
            aria-labelledby={tabId(current)}
        >
            <p className="mb-4 flex items-center gap-3 text-xs text-muted">
                {current === "Activities" ? (
                    <>
                        Timeline · Newest first
                        <label className="ml-auto flex items-center gap-1.5">
                            <input
                                type="checkbox"
                                checked={history.reactionsShown}
                                onChange={(event) => history.showReactions(event.target.checked)}
                            />
                            Show reactions
                        </label>
                    </>
                ) : history.reading.pending ? (
                    "Loading comments…"
                ) : history.threads.length || outbox.waiting.length ? (
                    "Item comments"
                ) : (
                    "No comments yet"
                )}
            </p>
            <ErrorText error={history.reading.error} />
            <ol>
                {current === "Comments" && <Comments feed={feed} />}
                {current === "Activities" && <Activities feed={feed} />}
            </ol>
        </div>
    )
}

export function Activities({ feed }: { feed?: RefObject<HTMLDivElement | null> }) {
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
