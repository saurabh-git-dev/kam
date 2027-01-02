import { useCallback, useEffect, useLayoutEffect, useRef, useState, type FocusEvent } from "react"

/** A row to draw, by its index, or empty space that stands for rows that are not drawn. */
export type WindowPart = { index: number; key: number } | { space: number; key: string }

/** Lists up to this long are drawn whole. */
const windowFrom = 100

/**
 * Draws only the rows of a long list that are in view, and a few around them, with space for the rest. The row that
 * holds the focus, and the rows in `keep`, stay drawn wherever they are, so the keyboard and scrolling to a row keep
 * working. Rows are direct children of the element `list` is put on, marked with their index in data-row; their
 * height is measured.
 */
export function useWindowedRows(
    count: number,
    {
        keep = [],
        overscan = 12,
        estimate = 40,
    }: { keep?: number[]; overscan?: number; estimate?: number } = {},
) {
    const windowed = count > windowFrom
    const element = useRef<HTMLElement | null>(null)
    const [shown, setShown] = useState({ start: 0, end: 2 * overscan, height: estimate })
    const [focused, setFocused] = useState<number>()

    const measure = useCallback(() => {
        const list = element.current
        if (!list || !windowed) return
        const rows = [...list.children].filter((one) => one.hasAttribute("data-row"))
        const drawn = rows.reduce((sum, row) => sum + row.getBoundingClientRect().height, 0)
        const top = list.getBoundingClientRect().top
        setShown((now) => {
            const height = drawn > 0 ? Math.round(drawn / rows.length) : now.height
            const from = Math.max(0, -top)
            const to = Math.max(from, innerHeight - top)
            const start = Math.max(0, Math.floor(from / height) - overscan)
            const end = Math.min(count, Math.ceil(to / height) + overscan)
            return now.start === start && now.end === end && now.height === height
                ? now
                : { start, end, height }
        })
    }, [count, overscan, windowed])

    useLayoutEffect(measure)
    useEffect(() => {
        if (!windowed) return
        let frame = 0
        const later = () => {
            cancelAnimationFrame(frame)
            frame = requestAnimationFrame(measure)
        }
        // Capturing sees the scrolling of any area the list is in, not only of the page.
        addEventListener("scroll", later, { capture: true, passive: true })
        addEventListener("resize", later)
        return () => {
            cancelAnimationFrame(frame)
            removeEventListener("scroll", later, { capture: true })
            removeEventListener("resize", later)
        }
    }, [measure, windowed])

    const parts: WindowPart[] = []
    if (!windowed) for (let at = 0; at < count; at += 1) parts.push({ index: at, key: at })
    else {
        const drawn = new Set<number>()
        for (let at = shown.start; at < Math.min(shown.end, count); at += 1) drawn.add(at)
        for (const at of [...keep, focused ?? -1]) if (at >= 0 && at < count) drawn.add(at)
        let next = 0
        for (const at of [...drawn].toSorted((a, b) => a - b)) {
            if (at > next) parts.push({ space: (at - next) * shown.height, key: "space-" + next })
            parts.push({ index: at, key: at })
            next = at + 1
        }
        if (next < count) parts.push({ space: (count - next) * shown.height, key: "space-" + next })
    }

    return {
        windowed,
        parts,
        /** Props for the element whose children are the rows. */
        list: {
            ref: (node: HTMLElement | null) => void (element.current = node),
            onFocus: (event: FocusEvent) => {
                const row = (event.target as Element)
                    .closest("[data-row]")
                    ?.getAttribute("data-row")
                if (row) setFocused(Number(row))
            },
        },
    }
}
