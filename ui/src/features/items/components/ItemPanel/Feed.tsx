import { Tabs, TabsContent, TabsList, TabsTrigger } from "@kam/ui"
import { useEffect, useRef, useState, type RefObject } from "react"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { feedFilters, type FeedFilter } from "../../feedFilters"
import type { ItemPanelHistory } from "../../hooks/useItemPanelHistory"
import { usePanel } from "./context"
import { DescriptionButton } from "./DescriptionButton"
import { DescriptionPost } from "./DescriptionPost"
import { FeedList } from "./FeedList"
import { feedFoot, feedHead, feedLook } from "./styles"
import { Title } from "./Title"

const about: Record<FeedFilter, string> = {
    Activity:
        "Comments and replies, and the changes that matter: status, assignees, priority, labels, dates, estimate, cycle, module, parent and sub-items, links, pull requests, branches and commits. Without description edits, comment edits, reactions, watching, reminders and snoozes.",
    Events: "Every entry of the history, one line each, oldest first: also description and comment edits, reactions, watching, reminders, snoozes, and code and chat-service events.",
}

/** What the loaded feed holds, counting each change and each comment: known once no older page is left. */
function loadedCount({ feed, reading }: ItemPanelHistory) {
    if (reading.pending || reading.more) return undefined
    return feed.reduce((sum, row) => {
        if (row.kind === "thread")
            return sum + (row.thread.first ? 1 : 0) + row.thread.replies.length
        if (row.kind === "change") return sum + row.entries.length
        return sum + 1
    }, 0)
}

/** How many entries each filter holds, where kam knows it. Activity is known once its feed is read to the start. */
function useCounts(): Partial<Record<FeedFilter, number>> {
    const { detail, filter, history } = usePanel()
    // Kept while another filter shows, so the count stays on its tab.
    const [activity, setActivity] = useState<number>()
    const loaded = filter === "Activity" ? loadedCount(history) : undefined
    if (loaded !== undefined && loaded !== activity) setActivity(loaded)
    if (!detail) return {}
    return { Activity: activity, Events: detail.counts.activities }
}

/**
 * Where the feed's scroll is: whether anything has gone under the header (a mark at the very top is out of sight),
 * whether the description card is cut off at the top, so the tabs row offers it, and whether more lies below.
 */
function useFeedEnds(feed: RefObject<HTMLDivElement | null>) {
    const mark = useRef<HTMLDivElement>(null)
    const card = useRef<HTMLDivElement>(null)
    const end = useRef<HTMLDivElement>(null)
    const [scrolled, setScrolled] = useState(false)
    const [past, setPast] = useState(false)
    const [more, setMore] = useState(false)
    useEffect(() => {
        const root = feed.current
        const parts = [mark.current, card.current, end.current]
        if (!root || parts.some((one) => !one) || typeof IntersectionObserver === "undefined")
            return
        const above = (one: IntersectionObserverEntry) =>
            one.boundingClientRect.top < (one.rootBounds?.top ?? 0)
        const watch = new IntersectionObserver(
            (entries) => {
                for (const one of entries) {
                    if (one.target === mark.current) setScrolled(!one.isIntersecting && above(one))
                    else if (one.target === end.current) setMore(!one.isIntersecting)
                    else setPast(one.intersectionRatio < 1 && above(one))
                }
            },
            { root, threshold: [0, 0.25, 0.5, 0.75, 1] },
        )
        for (const one of parts) if (one) watch.observe(one)
        return () => watch.disconnect()
    }, [feed])
    return { mark, card, end, scrolled, past, more }
}

/**
 * The main column under the panel's header: the title and the tabs row in one block that stays, then the feed's
 * scroll, with the description as its first card and the newest entry at the end.
 */
export function Feed({ feed }: { feed: RefObject<HTMLDivElement | null> }) {
    const { filter, setFilter, history } = usePanel()
    const counts = useCounts()
    const { mark, card, end, scrolled, past, more } = useFeedEnds(feed)
    const [row, setRow] = useState<HTMLDivElement | null>(null)
    return (
        <Tabs
            value={filter}
            onValueChange={(value) => setFilter(value as FeedFilter)}
            className="min-h-0 flex-1 gap-0"
        >
            <div className={feedHead(scrolled)}>
                <Title short={scrolled} />
                <div ref={setRow} className="flex h-ctl items-center gap-2 px-4 max-md:px-3">
                    <TabsList variant="pill" aria-label="Show in the feed">
                        {feedFilters.map((name) => (
                            <TabsTrigger key={name} value={name} title={about[name]}>
                                {name}
                                {counts[name] !== undefined && (
                                    <span className="font-normal text-ink-faint tabular-nums in-aria-selected:text-current">
                                        {counts[name]}
                                    </span>
                                )}
                            </TabsTrigger>
                        ))}
                    </TabsList>
                    <DescriptionButton shown={past} row={row} feed={feed} />
                </div>
            </div>
            <div className={feedLook} ref={feed} tabIndex={-1} data-item-feed>
                <div ref={mark} aria-hidden className="h-px" />
                <div ref={card}>
                    <DescriptionPost />
                </div>
                <TabsContent value={filter}>
                    {history.reading.pending && (
                        <p className="mb-4 text-xs text-ink-faint">Loading the feed…</p>
                    )}
                    <ErrorText error={history.reading.error} />
                    <ol>
                        <FeedList feed={feed} />
                    </ol>
                </TabsContent>
                <div ref={end} aria-hidden className="h-px" />
            </div>
            <div aria-hidden className="relative h-0 flex-none">
                <div className={feedFoot(more)} />
            </div>
        </Tabs>
    )
}
