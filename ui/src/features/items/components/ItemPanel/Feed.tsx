import { Tabs, TabsContent, TabsList, TabsTrigger } from "@kam/ui"
import { useEffect, useRef, useState, type ReactNode, type RefObject } from "react"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { panelTabs, type PanelTab } from "../../feedFilters"
import { usePanel } from "./context"
import { DescriptionPeek } from "./DescriptionPeek"
import { DescriptionPost } from "./DescriptionPost"
import { FeedList } from "./FeedList"
import { feedFoot, feedHead, feedLook, timeline } from "./styles"
import { Title } from "./Title"

const about: Record<PanelTab, string> = {
    Description: "The description of the item, where it is read and edited.",
    Activity:
        "Comments and replies, and the changes that matter: status, assignees, priority, labels, dates, estimate, cycle, module, parent and sub-items, links, pull requests, branches and commits. Without description edits, comment edits, reactions, watching, reminders and snoozes.",
    Events: "Every entry of the history, one line each, oldest first: also description and comment edits, reactions, watching, reminders, snoozes, and code and chat-service events.",
}

// A count the answer lacks, such as from an older server, shows no number rather than NaN.
function known(n: number) {
    return Number.isFinite(n) ? n : undefined
}

/** How many entries each filter holds, from the item's answer, so the tabs have them as the panel opens. */
function useCounts(): Partial<Record<PanelTab, number>> {
    const { detail } = usePanel()
    if (!detail) return {}
    const { comments, changes, activities } = detail.counts
    return { Activity: known(comments + changes), Events: known(activities) }
}

/**
 * Where the feed's scroll is: whether anything has gone under the header (a mark at the very top is out of sight),
 * and whether more lies below.
 */
function useFeedEnds(feed: RefObject<HTMLDivElement | null>) {
    const mark = useRef<HTMLDivElement>(null)
    const end = useRef<HTMLDivElement>(null)
    const [scrolled, setScrolled] = useState(false)
    const [more, setMore] = useState(false)
    useEffect(() => {
        const root = feed.current
        const parts = [mark.current, end.current]
        if (!root || parts.some((one) => !one) || typeof IntersectionObserver === "undefined")
            return
        const above = (one: IntersectionObserverEntry) =>
            one.boundingClientRect.top < (one.rootBounds?.top ?? 0)
        const watch = new IntersectionObserver(
            (entries) => {
                for (const one of entries) {
                    if (one.target === mark.current) setScrolled(!one.isIntersecting && above(one))
                    else setMore(!one.isIntersecting)
                }
            },
            { root },
        )
        for (const one of parts) if (one) watch.observe(one)
        return () => watch.disconnect()
    }, [feed])
    return { mark, end, scrolled, more }
}

/**
 * The main column under the panel's header: the title and the tabs row in one block that stays, then one scroll,
 * which holds the description on its tab, or the feed with the newest entry at the end. Until the item has a
 * comment, Activity starts with the description to read. On a phone the side column comes `after` the end, in the
 * same scroll.
 */
export function Feed({
    feed,
    after,
}: {
    feed: RefObject<HTMLDivElement | null>
    after?: ReactNode
}) {
    const { tab, setTab, filter, history, detail, writing, canEdit } = usePanel()
    const counts = useCounts()
    const { mark, end, scrolled, more } = useFeedEnds(feed)
    const uncommented = filter === "Activity" && detail?.counts.comments === 0
    return (
        <Tabs
            value={tab}
            onValueChange={(value) => setTab(value as PanelTab)}
            className="min-h-0 flex-1 gap-0"
        >
            <div className={feedHead(scrolled)}>
                <Title short={scrolled} />
                <div className="flex h-ctl items-center gap-2 px-4 max-md:px-3">
                    <TabsList variant="pill" aria-label="Show in the item">
                        {panelTabs.map((name) => (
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
                </div>
            </div>
            <div className={feedLook} ref={feed} tabIndex={-1} data-item-feed>
                <div ref={mark} aria-hidden className="h-px" />
                {tab === "Description" ? (
                    <TabsContent value="Description">
                        {/* A request to edit opens the editor afresh; an empty one opens in it. */}
                        <DescriptionPost
                            key={writing}
                            writing={writing > 0 || (canEdit && !detail?.description.trim())}
                        />
                    </TabsContent>
                ) : (
                    <TabsContent
                        value={tab}
                        className={timeline}
                        data-faded={filter === "Activity" || undefined}
                    >
                        {uncommented && <DescriptionPeek />}
                        {history.reading.pending && (
                            <p className="mb-4 text-xs text-ink-faint">Loading the feed…</p>
                        )}
                        <ErrorText error={history.reading.error} />
                        <ol>
                            <FeedList feed={feed} />
                        </ol>
                    </TabsContent>
                )}
                <div ref={end} aria-hidden className="h-px" />
                {after}
            </div>
            <div aria-hidden className="relative h-0 flex-none">
                <div className={feedFoot(more)} />
            </div>
        </Tabs>
    )
}
