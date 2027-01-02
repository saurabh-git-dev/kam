import type { KeyboardEvent, PointerEvent } from "react"
import { cn } from "./lib/utils"

const step = 16

/**
 * The edge of a panel that changes its width: dragged with the pointer, or moved with the arrow keys once focused
 * (Shift for larger steps, Home and End for the ends). It sits on the right edge of its positioned parent.
 */
export function ResizeEdge({
    label,
    width,
    min,
    max,
    onWidthChange,
    className,
}: {
    label: string
    width: number
    min: number
    max: number
    onWidthChange: (width: number) => void
    className?: string
}) {
    const set = (next: number) => onWidthChange(Math.round(Math.min(max, Math.max(min, next))))
    const drag = (event: PointerEvent<HTMLDivElement>) => {
        if (event.button !== 0) return
        event.preventDefault()
        const edge = event.currentTarget
        const from = event.clientX - width
        edge.setPointerCapture(event.pointerId)
        const move = (to: globalThis.PointerEvent) => set(to.clientX - from)
        const stop = () => {
            edge.removeEventListener("pointermove", move)
            edge.removeEventListener("pointerup", stop)
            edge.removeEventListener("pointercancel", stop)
        }
        edge.addEventListener("pointermove", move)
        edge.addEventListener("pointerup", stop)
        edge.addEventListener("pointercancel", stop)
    }
    const press = (event: KeyboardEvent<HTMLDivElement>) => {
        const by = event.shiftKey ? step * 3 : step
        const next = {
            ArrowLeft: width - by,
            ArrowRight: width + by,
            Home: min,
            End: max,
        }[event.key]
        if (next === undefined) return
        event.preventDefault()
        set(next)
    }
    return (
        // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- a focusable separator is how a resize edge takes the arrow keys
        <div
            role="separator"
            aria-orientation="vertical"
            aria-label={label}
            aria-valuenow={width}
            aria-valuemin={min}
            aria-valuemax={max}
            tabIndex={0}
            onPointerDown={drag}
            onKeyDown={press}
            className={cn(
                "absolute inset-y-0 -right-1 z-10 w-2 cursor-col-resize touch-none rounded-sm focus-ring select-none after:absolute after:inset-y-0 after:left-1/2 after:w-px after:-translate-x-1/2 after:transition-colors after:duration-120 hover:after:bg-primary motion-reduce:after:transition-none",
                className,
            )}
        />
    )
}
