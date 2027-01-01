import { useEffect, useLayoutEffect, useRef } from "react"

/** The nearest part of the page around a node that scrolls. */
function scrollerOf(node: HTMLElement | null) {
    for (let at = node?.parentElement; at; at = at.parentElement) {
        const flow = getComputedStyle(at).overflowY
        if ((flow === "auto" || flow === "scroll") && at.scrollHeight > at.clientHeight) return at
    }
    return null
}

type Earlier = { hasNextPage: boolean; isFetchingNextPage: boolean; fetchNextPage: () => unknown }

/**
 * How a channel's messages scroll: the view opens at the newest one, and the page before the earliest shown is read
 * when the reader scrolls up to it, with what they were reading kept in place. top goes on a mark above the first
 * message and end below the last. pageCount is how many pages are shown.
 */
export function useMessageScroll(pages: Earlier, loaded: boolean, pageCount: number) {
    const top = useRef<HTMLDivElement>(null)
    const end = useRef<HTMLParagraphElement>(null)
    const opened = useRef(false)
    const shown = useRef({ pages: 0, height: 0 })
    useEffect(() => {
        if (!loaded) return
        end.current?.scrollIntoView?.({ block: "end" })
        opened.current = true
    }, [loaded])
    // An earlier page comes in above what is read, so the view moves down by its height.
    useLayoutEffect(() => {
        const scroller = scrollerOf(top.current)
        if (!scroller) return
        if (opened.current && pageCount > shown.current.pages)
            scroller.scrollTop += scroller.scrollHeight - shown.current.height
        shown.current = { pages: pageCount, height: scroller.scrollHeight }
    })
    const { hasNextPage, isFetchingNextPage, fetchNextPage } = pages
    // It watches only once the view is at the newest message: the effect above ran before this one.
    useEffect(() => {
        const mark = top.current
        const waits = !loaded || !hasNextPage || isFetchingNextPage
        if (waits || !mark || typeof IntersectionObserver === "undefined") return
        const watch = new IntersectionObserver(([seen]) => seen.isIntersecting && fetchNextPage(), {
            rootMargin: "300px 0px 0px 0px",
        })
        watch.observe(mark)
        return () => watch.disconnect()
    }, [loaded, hasNextPage, isFetchingNextPage, fetchNextPage])
    return { top, end }
}
