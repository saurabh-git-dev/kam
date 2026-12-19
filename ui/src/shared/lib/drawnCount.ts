import { useEffect, useLayoutEffect, useRef, useState, type RefObject } from "react"

/**
 * How many of a long list's entries to draw: the first few, and more as the end of what is drawn comes near while
 * scrolling. A list of hundreds otherwise draws them all on every change, which phones feel. Give `end` to an element
 * after the last drawn entry, or before the first one for a list drawn from its end (`fromEnd`), whose view then stays
 * where it was as earlier entries are drawn above it.
 */
export function useDrawnCount(
    total: number,
    {
        first = 20,
        more = 40,
        root,
        atLeast = 0,
        fromEnd = false,
    }: {
        first?: number
        more?: number
        /** The element that scrolls, when it is not the page. */
        root?: RefObject<HTMLElement | null>
        /** Draw at least this many, such as down to an entry a link points to. */
        atLeast?: number
        /** The list is drawn from its end, and entries that arrive later are drawn as well. */
        fromEnd?: boolean
    } = {},
) {
    const [count, setCount] = useState(first)
    const [seen, setSeen] = useState(total)
    if (fromEnd && total !== seen) {
        setSeen(total)
        if (total > seen) setCount((now) => now + total - seen)
    }
    const end = useRef<HTMLLIElement>(null)
    const fromBottom = useRef<number | null>(null)
    // Without an observer (old browsers, tests) there is no scrolling to wait for.
    const drawn =
        typeof IntersectionObserver === "undefined"
            ? total
            : Math.min(Math.max(count, atLeast), total)
    function drawMore(to: (now: number) => number) {
        const area = root?.current
        if (fromEnd && area) fromBottom.current = area.scrollHeight - area.scrollTop
        setCount(to)
    }
    useLayoutEffect(() => {
        const area = root?.current
        if (area && fromBottom.current !== null)
            area.scrollTo({ top: area.scrollHeight - fromBottom.current })
        fromBottom.current = null
    }, [drawn, root])
    useEffect(() => {
        const mark = end.current
        if (!mark || drawn >= total) return
        const watch = new IntersectionObserver(
            (entries) => {
                if (entries.some((one) => one.isIntersecting)) drawMore(() => drawn + more)
            },
            { root: root?.current, rootMargin: "800px" },
        )
        watch.observe(mark)
        return () => watch.disconnect()
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [drawn, total, more, root])
    return { drawn, end, drawAll: () => drawMore(() => total) }
}
