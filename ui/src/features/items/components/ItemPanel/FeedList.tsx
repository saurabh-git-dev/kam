import { ChevronRight } from "@kam/ui/icons"
import type { RefObject } from "react"
import { DayLine } from "../../../../shared/components/DayLine"
import { dayOf } from "../../../../shared/lib/dates"
import { useDrawnCount } from "../../../../shared/lib/drawnCount"
import { DevelopmentActivity } from "../../DevelopmentLinks"
import { showsComments } from "../../feedFilters"
import type { ItemPanelHistory } from "../../hooks/useItemPanelHistory"
import { useOlderComments } from "../../hooks/useOlderComments"
import { ChangeGroup } from "./ChangeGroup"
import { CommentEvent, commentFields } from "./CommentEvent"
import { AwayReplies, Conversation, Privately, awayThreads } from "./Comments"
import { usePanel, type Entry } from "./context"
import { DescriptionEvent } from "./DescriptionEvent"
import { HistoryEntry } from "./HistoryEntry"
import { foldLook, repliesLook } from "./styles"
import { WaitingComment } from "./WaitingComment"

const batch = 30

/**
 * The feed, oldest first, drawn from the newest up; what a link points to, the first unread comment and what waits
 * to be sent are drawn at once.
 */
export function FeedList({ feed }: { feed?: RefObject<HTMLDivElement | null> }) {
    const { history, linked, newFrom, unreadComments, outbox, filter } = usePanel()
    const rows = history.feed
    const wanted = (one: number) =>
        one === newFrom || "comment-" + one === linked || unreadComments.includes(one)
    const from = rows.findIndex(
        (row) =>
            row.kind === "thread" &&
            (wanted(row.thread.id) ||
                row.thread.replies.some((one) => wanted(one.id)) ||
                outbox.waiting.some((one) => one.thread === row.thread.id)),
    )
    const { drawn, end, drawAll } = useDrawnCount(rows.length, {
        first: batch,
        more: batch,
        root: feed,
        atLeast: from < 0 ? 0 : rows.length - from,
        fromEnd: true,
    })
    const { more, loadingMore, loadMore, pending } = history.reading
    const older = useOlderComments(feed, history.reading, drawn >= rows.length)
    const comments = showsComments(filter)
    const waiting = comments ? outbox.waiting.filter((one) => one.thread === null) : []
    if (!pending && !more && !rows.length && !waiting.length)
        return <li className="text-xs text-ink-faint">Nothing here yet.</li>
    return [
        (drawn < rows.length || more) && (
            <li key="earlier" ref={drawn < rows.length ? end : older}>
                <button
                    className={foldLook}
                    disabled={loadingMore}
                    onClick={drawn < rows.length ? drawAll : loadMore}
                >
                    <ChevronRight size={14} />
                    {loadingMore ? "Loading earlier entries…" : "Show earlier entries"}
                </button>
            </li>
        ),
        ...rows.slice(rows.length - drawn).flatMap((row, i, shown) => [
            (!i || dayOf(row.at) !== dayOf(shown[i - 1].at)) && (
                <li key={"day-" + row.key} data-day-line className="mb-4">
                    <DayLine at={row.at} />
                </li>
            ),
            <Row key={row.key} row={row} />,
        ]),
        ...(comments ? awayThreads(history.threads, outbox) : []).map((thread) => (
            <AwayReplies key={"away-" + thread} thread={thread} />
        )),
        ...waiting.map((one) => <WaitingComment key={one.localId} comment={one} />),
    ]
}

function Row({ row }: { row: ItemPanelHistory["feed"][number] }) {
    if (row.kind === "thread") return <Conversation thread={row.thread} />
    if (row.kind === "code") return <DevelopmentActivity event={row.event} />
    if (row.entries.length > 1) return <ChangeGroup entries={row.entries} />
    return <Change entry={row.entries[0]} />
}

function Change({ entry: h }: { entry: Entry }) {
    const { history } = usePanel()
    if (commentFields.has(h.field)) return <CommentEvent entry={h} />
    if (h.field === "description") return <DescriptionEvent entry={h} />
    return (
        <HistoryEntry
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
    )
}
