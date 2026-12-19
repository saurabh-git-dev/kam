import { useEffect, useRef, useState } from "react"
import type { Item } from "../../items/boardDisplay"

/**
 * The items picked for a change of several at once. A click toggles one; Shift extends from the last one picked
 * across the items in the order they are shown; Ctrl/⌘+A picks every shown item and Esc lets go of them.
 */
export function useBoardSelection(shown: Item[], canEdit: boolean) {
    const [selection, setSelection] = useState<Set<string> | null>(null)
    const anchor = useRef("")
    const selecting = !!selection?.size
    function pick(id: string, range = false) {
        const next = new Set(selection)
        const order = shown.map((item) => item.id)
        const from = order.indexOf(anchor.current)
        const to = order.indexOf(id)
        if (range && from >= 0 && to >= 0) {
            for (const one of order.slice(Math.min(from, to), Math.max(from, to) + 1)) next.add(one)
        } else if (next.has(id)) next.delete(id)
        else next.add(id)
        anchor.current = id
        setSelection(next.size ? next : null)
    }
    useEffect(() => {
        if (!canEdit) return
        const keys = (event: KeyboardEvent) => {
            const target = event.target as HTMLElement
            if (target.closest("input,textarea,select,[contenteditable=true],[role=dialog]")) return
            if (event.key === "Escape" && selecting) setSelection(null)
            if (
                event.key.toLowerCase() === "a" &&
                (event.ctrlKey || event.metaKey) &&
                shown.length
            ) {
                event.preventDefault()
                setSelection(new Set(shown.map((item) => item.id)))
            }
        }
        window.addEventListener("keydown", keys)
        return () => window.removeEventListener("keydown", keys)
    }, [canEdit, selecting, shown])
    return { selection, setSelection, selecting, pick }
}

/** A long press on a phone starts selecting: it picks the card, and the click that follows doesn't open it. */
export function useLongPress(press: () => void) {
    const timer = useRef(0)
    const pressed = useRef(false)
    const stop = () => window.clearTimeout(timer.current)
    return {
        handlers: {
            onTouchStart: () => {
                pressed.current = false
                timer.current = window.setTimeout(() => {
                    pressed.current = true
                    press()
                }, 500)
            },
            onTouchEnd: stop,
            onTouchMove: stop,
        },
        /** Whether the click now is the end of a long press. */
        wasPress: () => {
            const was = pressed.current
            pressed.current = false
            return was
        },
    }
}
