import { useLayoutEffect, useRef, useState, type CSSProperties } from "react"

/**
 * What the table's pinned columns need: the key column's width, where the title column starts, and whether the
 * table has scrolled sideways under them. The table scrolls in the board's area, its parent.
 */
export function useTablePins() {
    const table = useRef<HTMLTableElement>(null)
    const key = useRef<HTMLTableCellElement>(null)
    const [width, setWidth] = useState(0)
    const [scrolled, setScrolled] = useState(false)
    useLayoutEffect(() => {
        const cell = key.current
        const area = table.current?.parentElement
        if (!cell || !area) return
        const measure = () => setWidth(cell.getBoundingClientRect().width)
        const scroll = () => setScrolled(area.scrollLeft > 0)
        measure()
        scroll()
        const sized =
            typeof ResizeObserver === "undefined" ? undefined : new ResizeObserver(measure)
        sized?.observe(cell)
        area.addEventListener("scroll", scroll, { passive: true })
        return () => {
            sized?.disconnect()
            area.removeEventListener("scroll", scroll)
        }
    }, [])
    return { table, key, scrolled, style: { "--key": width + "px" } as CSSProperties }
}
