import { useEffect, useRef, useState, type RefObject } from "react"
import { markLinked } from "../../../shared/components/linked"
import { commentLine, isAtEnd, placeOf, sideOf, type Target } from "../commentPlace"
import { useReaderScroll } from "./useReaderScroll"

/** New comments that are out of view, oldest first, and which way the first of them is. */
export type Arrived = { ids: number[]; side: "above" | "below" }

/**
 * Holds the comments at a target while they, their pictures and older pages come in, until the reader scrolls.
 * Whoever scrolls to the end follows the newest again; anyone else keeps their place and is told what arrived.
 */
export function useHeldPlace(feed: RefObject<HTMLDivElement | null>, active: boolean) {
    /** Nothing while the reader is on their own. */
    const targetRef = useRef<Target | null>(null)
    const placeRef = useRef({ top: 0, atEnd: false })
    const [arrived, setArrived] = useState<Arrived>()

    function hold(area: HTMLElement) {
        const at = targetRef.current
        if (at) area.scrollTo({ top: placeOf(area, at) })
        const line = at?.at === "comment" ? commentLine(at.id) : undefined
        // While its comment is looked for on older pages, the list only waits at the end.
        placeRef.current = { top: area.scrollTop, atEnd: line !== null && isAtEnd(area) }
        if (!line || at?.at !== "comment" || !at.mark) return
        at.mark = false
        markLinked(line)
    }
    /** Goes to the target, and tells of those of `ids` that are out of view then. */
    function settle(ids: number[]) {
        const area = feed.current
        if (!area) return
        hold(area)
        const away = ids.filter((id) => sideOf(area, id))
        const side = away.length ? sideOf(area, away[0]) : undefined
        setArrived((old) => {
            if (!side) return undefined
            return old?.side === side && old.ids.join() === away.join() ? old : { ids: away, side }
        })
    }

    const again = useRef(() => {})
    useEffect(() => {
        again.current = () => settle(arrived?.ids ?? [])
    })
    useEffect(() => {
        const area = feed.current
        if (!active || !area || typeof ResizeObserver === "undefined") return
        const sizes = new ResizeObserver(() => again.current())
        for (const part of [area, ...area.children]) sizes.observe(part)
        return () => sizes.disconnect()
    }, [active, feed])

    useReaderScroll(feed, active, {
        scrolled: () => {
            const area = feed.current
            if (!area || Math.abs(area.scrollTop - placeRef.current.top) < 1) return
            targetRef.current = isAtEnd(area) ? { at: "newest" } : null
            again.current()
        },
        held: () => (targetRef.current = null),
    })
    return { targetRef, placeRef, arrived, settle }
}
