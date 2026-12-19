import { useEffect, useState } from "react"
import { layouts, readDisplay, type Display, type Layout } from "../../items/boardDisplay"

type Arrangement = { layout: Layout; display: Display }

/** The layout and display this browser last used for the board, read from what an older version may have stored. */
export function savedArrangement(key: string): Arrangement {
    let text: string | null = null,
        layout: unknown,
        version: unknown
    try {
        text = localStorage.getItem(key)
        const stored = JSON.parse(text ?? "{}")
        layout = stored?.layout
        version = stored?.version
    } catch {
        /* Storage can be blocked. */
    }
    const display = readDisplay(text)
    const known = layouts.find((one) => one === layout)
    if (known && known !== "board") return { layout: known, display }
    // Version 2 automatically persisted grouped columns, even without a user choice.
    if (version === 2 && display.group === "stateGroup") display.group = "state"
    return { layout: "board", display }
}

/** How the board is laid out and displayed, kept in this browser per project. */
export function useBoardArrangement(workspace: string, projectKey: string) {
    const key = "kam.board." + workspace + "." + projectKey
    const [arrangement, setArrangement] = useState(() => savedArrangement(key))
    const { layout, display } = arrangement
    useEffect(() => {
        try {
            localStorage.setItem(key, JSON.stringify({ version: 3, layout, ...display }))
        } catch {
            /* Storage can be blocked. */
        }
    }, [key, layout, display])
    return {
        layout,
        display,
        setArrangement,
        setLayout: (chosen: Layout) =>
            setArrangement((current) => ({ ...current, layout: chosen })),
        arrange: (change: Partial<Display>) =>
            setArrangement((current) => ({
                ...current,
                display: { ...current.display, ...change },
            })),
    }
}
