import { useEffect, useLayoutEffect, useRef, type RefObject } from "react"
import { showLinked, useHash } from "../../../shared/components/linked"
import type { ItemTab } from "../components/ItemPanel/context"
import type { ItemPanelHistory } from "./useItemPanelHistory"

/**
 * Where the comments are scrolled to. A link to a comment opens the Comments tab and shows it; otherwise new comments
 * by others are shown once, from the first; otherwise the newest comment at the bottom. A linked comment on an older
 * page is looked for page by page; one that is not there by the last page is let be.
 */
export function useItemPanelScroll({
    feed,
    current,
    setTab,
    comments,
    reading,
    ready,
    split,
    added,
    unreadComments,
}: {
    /** The list of comments or of the timeline, which scrolls. */
    feed: RefObject<HTMLDivElement | null>
    current: ItemTab
    setTab: (tab: ItemTab) => void
    /** The comments read, deleted ones too. */
    comments: number[]
    reading: ItemPanelHistory["reading"]
    ready: boolean
    split: boolean
    /** Comments this person added since the panel opened. */
    added: number
    unreadComments: number[]
}) {
    const linked = /^comment-\d+$/.exec(useHash())?.[0]
    const followed = useRef("")
    const found = !!linked && comments.some((one) => "comment-" + one === linked)
    const looking = !!linked && ready && !found && current === "Comments" && !reading.pending
    // Not on the pages read: the next older page may have it, until there is none.
    const linkGone = looking && !reading.more
    const { more, loadingMore } = reading
    useEffect(() => {
        if (looking && more && !loadingMore) reading.loadMore()
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [looking, more, loadingMore, comments.length])
    useLayoutEffect(() => {
        if (linked) setTab("Comments")
        else followed.current = ""
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [linked])
    const firstUnread = unreadComments.length ? Math.min(...unreadComments) : 0
    const scrolledTo = useRef(0)
    // The newest comment is shown once the first page is there, and again after the person adds one; older pages
    // coming in above leave the place as it is.
    const shown = useRef({ at: "", added: 0 })
    const loaded = ready && !reading.pending
    useLayoutEffect(() => {
        const area = feed.current
        if (current !== "Comments" || !area || !loaded) return
        const view = current + (split ? " split" : "")
        const first = shown.current.at !== view
        const own = shown.current.added !== added
        shown.current = { at: view, added }
        const target = linked && followed.current !== linked && document.getElementById(linked)
        const fresh = firstUnread ? document.getElementById("comment-" + firstUnread) : null
        if (target) {
            followed.current = linked
            showLinked(target, area)
        } else if (fresh) {
            if (scrolledTo.current !== firstUnread) fresh.scrollIntoView({ block: "center" })
            scrolledTo.current = firstUnread
        } else if (own || (first && !linked) || (linkGone && followed.current !== linked)) {
            if (linkGone) followed.current = linked ?? ""
            area.scrollTo({ top: area.scrollHeight })
        }
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [current, added, loaded, split, linked, linkGone, firstUnread, comments.length])
    useLayoutEffect(() => {
        if (current !== "Comments") shown.current.at = ""
    }, [current])
    return { linked, linkGone }
}
