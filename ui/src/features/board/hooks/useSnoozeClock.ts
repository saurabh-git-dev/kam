import { useEffect, useState } from "react"
import type { Item } from "../../items/boardDisplay"

/** The time the board was last drawn for snoozes: it is drawn again when the next snooze ends. */
export function useSnoozeClock(items: Item[] | undefined) {
    const [clock, setClock] = useState(() => Date.now())
    useEffect(() => {
        const current = Date.now()
        let next = Infinity
        for (const item of items ?? []) {
            const expiration = Date.parse(item.snoozedUntil ?? "")
            if (expiration > current) next = Math.min(next, expiration)
        }
        if (next === Infinity) return
        const timer = window.setTimeout(
            () => setClock(Date.now()),
            Math.min(next - current, 2_147_000_000),
        )
        return () => window.clearTimeout(timer)
    }, [items, clock])
    // oxlint-disable-next-line react/purity -- a redraw for another reason shows the time it happens
    return Math.max(clock, Date.now())
}
