import { useEffect, useLayoutEffect, useRef, useState, type RefObject } from "react"
import { useHash } from "../../../shared/components/CopyLink"
import type { ItemTab } from "../components/ItemPanel/context"
import { commentLine, startOf, type Target } from "../commentPlace"
import { useHeldPlace } from "./useHeldPlace"
import type { ItemPanelHistory } from "./useItemPanelHistory"

type Comments = {
    feed: RefObject<HTMLDivElement | null>
    current: ItemTab
    setTab: (tab: ItemTab) => void
    /** The comments read, deleted ones too. */
    comments: number[]
    /** Those of them that someone else wrote. */
    others: number[]
    reading: ItemPanelHistory["reading"]
    ready: boolean
    split: boolean
    added: number
    firstUnread: number
    /** What is unread is still being asked for. */
    unreadPending: boolean
}

/**
 * Where the comments are scrolled to, one target at a time: the comment a link points to, else the first unread one,
 * else the newest. A comment the person sends takes them to the newest, and one that arrives is followed at the end.
 */
export function useItemPanelScroll(props: Comments) {
    const { feed, current, setTab, comments, others, reading } = props
    const { split, added, firstUnread, unreadPending } = props
    const linked = /^comment-\d+$/.exec(useHash())?.[0]
    const loaded = props.ready && !reading.pending && current === "Comments"
    const view = loaded ? "comments" + (split ? " split" : "") : ""
    const { targetRef, placeRef, arrived, settle, keepPlace } = useHeldPlace(feed, loaded)
    const newest = Math.max(0, ...comments)
    const oldest = Math.min(newest, ...comments)
    const latest = useRef(comments)
    useLayoutEffect(() => {
        latest.current = comments
    })
    const [newFrom, setNewFrom] = useState(0)
    const seen = useRef({
        view: "",
        linked: "",
        added: 0,
        newest: 0,
        oldest: 0,
        unreadPending: false,
    })

    function aim(next: Target) {
        targetRef.current = next
        setNewFrom(next.at === "comment" && next.block === "start" ? next.id : 0)
    }
    /** Aims at what was just opened, linked to or sent. Otherwise it gives the comments that arrived meanwhile. */
    function aimAtNews() {
        const before = seen.current
        const at = targetRef.current
        const opened = before.view !== view
        const follow = !!linked && before.linked !== linked
        // The list of unread comments came after the comments did, and the reader has not moved yet.
        const late = before.unreadPending && !unreadPending && !!at
        seen.current = {
            view,
            linked: linked ?? "",
            added,
            newest: Math.max(before.newest, newest),
            oldest,
            unreadPending: unreadPending && (opened || before.unreadPending),
        }
        const atLink = at?.at === "comment" && "comment-" + at.id === linked
        if (follow || (late && atLink)) {
            const id = Number(linked!.slice("comment-".length))
            const block = id === firstUnread ? "start" : "center"
            aim({ at: "comment", id, block, mark: follow || (atLink && at.mark) })
        } else if (firstUnread && (opened || late))
            aim({ at: "comment", id: firstUnread, block: "start" })
        else if (opened || before.added !== added) aim({ at: "newest" })
        else return others.filter((id) => id > before.newest)
        return []
    }

    useLayoutEffect(() => {
        if (linked) setTab("Comments")
        else seen.current.linked = ""
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [linked])

    useLayoutEffect(() => {
        const area = feed.current
        if (!view || !area) {
            seen.current.view = ""
            return
        }
        if (oldest < seen.current.oldest) keepPlace()
        const fresh = aimAtNews()
        if (fresh.length && targetRef.current && placeRef.current.atEnd) {
            // A reply higher up doesn't take the reader away from the end.
            const from = fresh.find((id) => {
                const line = commentLine(id)
                return line && startOf(area, line) > area.scrollTop
            })
            targetRef.current = { at: "newest", from }
        }
        const waiting = arrived?.ids.filter((id) => comments.includes(id)) ?? []
        // oxlint-disable-next-line react/set-state-in-effect -- what is out of view is only known once it is laid out
        settle([...waiting, ...fresh])
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [view, linked, added, firstUnread, unreadPending, newest, oldest, comments.length])

    // A target on an older page is looked for page by page. One that is on none of them is let be.
    const { more, fetching, error } = reading
    useEffect(() => {
        const at = targetRef.current
        if (!view || at?.at !== "comment" || comments.includes(at.id)) return
        if (!more) targetRef.current = { at: "newest" }
        // Reading the comments again stops the older page on its way, so it is asked for after that.
        else if (!fetching && !error) reading.loadMore()
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [view, linked, firstUnread, more, fetching, oldest, comments.length])

    const showArrived = () => {
        if (!arrived) return
        aim({ at: "comment", id: arrived.ids[0], block: "start" })
        settle(arrived.ids)
    }
    const revealNewest = () =>
        requestAnimationFrame(() =>
            commentLine(Math.max(0, ...latest.current))?.scrollIntoView({ block: "nearest" }),
        )
    return {
        linked,
        /** The comment the "New" line is over. */
        newFrom: others.includes(newFrom) ? newFrom : 0,
        arrived: loaded ? arrived : undefined,
        showArrived,
        revealNewest,
    }
}
