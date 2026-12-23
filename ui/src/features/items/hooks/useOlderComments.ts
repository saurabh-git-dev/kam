import { useEffect, useRef, type RefObject } from "react"
import type { ItemPanelHistory } from "./useItemPanelHistory"

/** Reads older comments as the reader comes near the first of those read. Give `mark` to an element before them. */
export function useOlderComments(
    feed: RefObject<HTMLElement | null> | undefined,
    reading: ItemPanelHistory["reading"],
    allDrawn: boolean,
) {
    const mark = useRef<HTMLLIElement>(null)
    // After an error the button asks again. A refresh on its way would be stopped by asking for older ones.
    const waits = allDrawn && reading.more && !reading.fetching && !reading.error
    const latest = useRef(reading.loadMore)
    useEffect(() => {
        latest.current = reading.loadMore
    })
    useEffect(() => {
        if (!waits || !mark.current || typeof IntersectionObserver === "undefined") return
        const watch = new IntersectionObserver(
            (entries) => {
                if (entries.some((one) => one.isIntersecting)) latest.current()
            },
            { root: feed?.current, rootMargin: "400px" },
        )
        watch.observe(mark.current)
        return () => watch.disconnect()
    }, [waits, feed])
    return mark
}
