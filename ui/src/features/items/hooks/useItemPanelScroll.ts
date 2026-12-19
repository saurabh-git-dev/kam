import { useLayoutEffect, useRef, type RefObject } from "react"
import { showLinked, useHash } from "../../../shared/components/linked"
import type { Entry, ItemTab } from "../components/ItemPanel/context"

/**
 * Where the comments are scrolled to. A link to a comment opens the Comments tab and shows it; otherwise new comments
 * by others are shown once, from the first; otherwise the newest comment at the bottom.
 */
export function useItemPanelScroll({
    feed,
    current,
    setTab,
    comments,
    ready,
    split,
    added,
    unreadComments,
}: {
    /** The list of comments or of the timeline, which scrolls. */
    feed: RefObject<HTMLDivElement | null>
    current: ItemTab
    setTab: (tab: ItemTab) => void
    comments: Entry[]
    ready: boolean
    split: boolean
    /** Comments this person added since the panel opened. */
    added: number
    unreadComments: number[]
}) {
    const linked = /^comment-\d+$/.exec(useHash())?.[0]
    const followed = useRef("")
    const linkGone = !!linked && ready && !comments.some((one) => "comment-" + one.id === linked)
    useLayoutEffect(() => {
        if (linked) setTab("Comments")
        else followed.current = ""
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [linked])
    const firstUnread = unreadComments.length ? Math.min(...unreadComments) : 0
    const scrolledTo = useRef(0)
    useLayoutEffect(() => {
        const area = feed.current
        if (current !== "Comments" || !area) return
        const target = linked && followed.current !== linked && document.getElementById(linked)
        const fresh = firstUnread ? document.getElementById("comment-" + firstUnread) : null
        if (target) {
            followed.current = linked
            showLinked(target, area)
        } else if (fresh) {
            if (scrolledTo.current !== firstUnread) fresh.scrollIntoView({ block: "center" })
            scrolledTo.current = firstUnread
        } else if (!linked || followed.current === linked || linkGone)
            area.scrollTo({ top: area.scrollHeight })
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [current, added, ready, split, linked, linkGone, firstUnread])
    return { linked, linkGone }
}
