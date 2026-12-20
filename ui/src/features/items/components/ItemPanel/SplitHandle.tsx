import { useState, type CSSProperties, type KeyboardEvent, type PointerEvent } from "react"

// The width of the overview in the split view, as a share of the item's body. This browser keeps it.
const key = "kam.itemSplit"
const standard = 52
const least = 25
const most = 75
const keep = (share: number) => Math.min(most, Math.max(least, Math.round(share * 10) / 10))

function saved() {
    const share = Number(localStorage.getItem(key))
    return share ? keep(share) : standard
}

/** The overview's share of the split view, and the columns of the body that give it. */
export function useSplit() {
    const [share, setShare] = useState(saved)
    const save = (next: number) => {
        const kept = keep(next)
        setShare(kept)
        localStorage.setItem(key, String(kept))
    }
    const columns: CSSProperties = { gridTemplateColumns: `${share}% minmax(0,1fr)` }
    return { share, save, columns }
}

/** The line between the overview and the tabs, dragged or moved with the arrow keys; a double click puts it back. */
export function SplitHandle({ share, save }: { share: number; save: (share: number) => void }) {
    const drag = (event: PointerEvent<HTMLDivElement>) => {
        const body = event.currentTarget.parentElement
        if (!body) return
        event.preventDefault()
        event.currentTarget.setPointerCapture(event.pointerId)
        const box = body.getBoundingClientRect()
        const move = (at: globalThis.PointerEvent) =>
            save(((at.clientX - box.left) / box.width) * 100)
        const stop = () => {
            removeEventListener("pointermove", move)
            removeEventListener("pointerup", stop)
        }
        addEventListener("pointermove", move)
        addEventListener("pointerup", stop)
    }
    const step = (event: KeyboardEvent<HTMLDivElement>) => {
        const by = { ArrowLeft: -2, ArrowRight: 2 }[event.key]
        if (by === undefined) return
        event.preventDefault()
        save(share + by)
    }
    return (
        <div
            role="separator"
            aria-orientation="vertical"
            aria-label="Width of the overview"
            aria-valuenow={Math.round(share)}
            aria-valuemin={least}
            aria-valuemax={most}
            tabIndex={0}
            title="Drag to change the width; double-click to reset"
            onPointerDown={drag}
            onKeyDown={step}
            onDoubleClick={() => save(standard)}
            style={{ left: `calc(${share}% - 3px)` }}
            className="absolute inset-y-0 z-20 w-1.5 cursor-col-resize touch-none hover:bg-primary/30 focus-visible:bg-primary/40 focus-visible:outline-none"
        />
    )
}
