import { useState } from "react"
import { sizeOf, whole, type Size } from "./geometry"
import type { Edit } from "./marks"

export const untouched = (image: Size): Edit => ({ crop: whole(image), size: image, marks: [] })

/** The steps taken on a picture, for undo, redo and reset. Reset is a step too, so it can be undone. */
export function useEditHistory(image: Size) {
    const [history, setHistory] = useState({ steps: [untouched(image)], at: 0 })
    const { steps, at } = history
    const edit = steps[at]
    const go = (to: number) => setHistory({ steps, at: to })
    return {
        edit,
        change(next: Partial<Edit>) {
            const step = { ...edit, ...next }
            // A new crop starts at its own size.
            if (next.crop && !next.size) step.size = sizeOf(next.crop)
            setHistory({ steps: [...steps.slice(0, at + 1), step], at: at + 1 })
        },
        canUndo: at > 0,
        canRedo: at < steps.length - 1,
        undo: () => at > 0 && go(at - 1),
        redo: () => at < steps.length - 1 && go(at + 1),
        reset() {
            if (edit !== steps[0])
                setHistory({ steps: [...steps.slice(0, at + 1), steps[0]], at: at + 1 })
        },
        changed: edit !== steps[0],
    }
}
