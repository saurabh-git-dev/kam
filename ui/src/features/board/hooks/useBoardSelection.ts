import { useRef, useState } from "react"
import { useShortcuts } from "../../../shared/keyboard/useShortcuts"
import type { Item } from "../../items/boardDisplay"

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
    useShortcuts(
        {
            "board-select-none": selecting ? () => setSelection(null) : undefined,
            "board-select-all": shown.length
                ? () => setSelection(new Set(shown.map((item) => item.id)))
                : undefined,
        },
        { enabled: canEdit },
    )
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
        wasPress: () => {
            const was = pressed.current
            pressed.current = false
            return was
        },
    }
}
