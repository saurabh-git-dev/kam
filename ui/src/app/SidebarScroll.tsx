import { cn } from "@kam/ui"
import { useLayoutEffect, useRef, useState, type ReactNode } from "react"

/**
 * The sidebar's projects, scrolling on their own when the window is too short for all of them, so the pages above and
 * the footer stay put. An edge with more beyond it fades.
 */
export function SidebarScroll({ children }: { children: ReactNode }) {
    const area = useRef<HTMLDivElement>(null)
    const [edges, setEdges] = useState({ above: false, below: false })
    const measure = () => {
        const node = area.current
        if (!node) return
        const above = node.scrollTop > 0
        const below = node.scrollTop + node.clientHeight < node.scrollHeight - 1
        setEdges((now) => (now.above === above && now.below === below ? now : { above, below }))
    }
    useLayoutEffect(() => {
        const node = area.current
        measure()
        if (!node || typeof ResizeObserver === "undefined") return
        const watch = new ResizeObserver(measure)
        watch.observe(node)
        for (const child of node.children) watch.observe(child)
        return () => watch.disconnect()
    })
    return (
        <div
            ref={area}
            onScroll={measure}
            className={cn(
                "-mx-2 slim-scrollbar min-h-24 flex-1 overflow-y-auto px-2",
                edges.above && "mask-t-from-90%",
                edges.below && "mask-b-from-90%",
            )}
        >
            {children}
        </div>
    )
}
