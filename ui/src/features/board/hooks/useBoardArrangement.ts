import { useEffect, useState } from "react"
import { layouts, readDisplay, type Display, type Layout } from "../../items/boardDisplay"

/** Where an item goes when a change moves it to another group: followed and flashed, on top, or held in place. */
export const landings = ["flash", "top", "hold"] as const
export type Landing = (typeof landings)[number]

type Arrangement = { layout: Layout; display: Display; landing: Landing }

/** The layout and display this browser last used for the board, read from what an older version may have stored. */
export function savedArrangement(key: string): Arrangement {
    let text: string | null = null,
        layout: unknown,
        version: unknown,
        landing: unknown
    try {
        text = localStorage.getItem(key)
        const stored = JSON.parse(text ?? "{}")
        layout = stored?.layout
        version = stored?.version
        landing = stored?.landing
    } catch {
        /* Storage can be blocked. */
    }
    const display = readDisplay(text)
    const known = layouts.find((one) => one === layout)
    const lands = landings.find((one) => one === landing) ?? "flash"
    if (known && known !== "board") return { layout: known, display, landing: lands }
    // Version 2 automatically persisted grouped columns, even without a user choice.
    if (version === 2 && display.group === "stateGroup") display.group = "state"
    return { layout: "board", display, landing: lands }
}

export function useBoardArrangement(workspace: string, projectKey: string) {
    const key = "kam.board." + workspace + "." + projectKey
    const [arrangement, setArrangement] = useState(() => savedArrangement(key))
    const { layout, display, landing } = arrangement
    useEffect(() => {
        try {
            localStorage.setItem(key, JSON.stringify({ version: 3, layout, landing, ...display }))
        } catch {
            /* Storage can be blocked. */
        }
    }, [key, layout, display, landing])
    return {
        layout,
        display,
        landing,
        setLanding: (chosen: Landing) =>
            setArrangement((current) => ({ ...current, landing: chosen })),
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
