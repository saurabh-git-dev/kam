import { useEffect, useState } from "react"
import type { LoopName } from "@kam/ui/kam-character"
import { LivelyMark } from "./LivelyMark"

// A wait longer than 400 ms gets a line over its placeholders: the lively mark and what is loading. Quick loads stay
// plain placeholders; the line's room is kept from the start so nothing moves when it comes.

const showAfterMs = 400
const loadedBeforeKey = "kam.loadedBefore"
let pageLoaded = false

/** Flip only for the very first load ever, walk for a page's first load, juggle for every wait in place. */
function loopFor(page: boolean): LoopName {
    if (!page || pageLoaded) return "juggle"
    pageLoaded = true
    try {
        if (localStorage.getItem(loadedBeforeKey)) return "walk"
        localStorage.setItem(loadedBeforeKey, "1")
        return "flip"
    } catch {
        return "walk"
    }
}

export function LoadingLine({
    label,
    size = 22,
    page = false,
    className = "",
}: {
    label: string
    size?: number
    /** A whole page's first load, rather than a wait in place. */
    page?: boolean
    className?: string
}) {
    const [shown, setShown] = useState(false)
    const [loop] = useState(() => loopFor(page))
    useEffect(() => {
        const timer = setTimeout(() => setShown(true), showAfterMs)
        return () => clearTimeout(timer)
    }, [])
    return (
        <div
            className={"flex h-9 shrink-0 items-center gap-2.5 text-sm text-ink-faint " + className}
            aria-hidden
        >
            {shown && (
                <>
                    <span
                        className="grid place-items-end"
                        style={{ width: size + 2, height: size + 2 }}
                    >
                        <LivelyMark size={size} loop={loop} />
                    </span>
                    {label}…
                </>
            )}
        </div>
    )
}
