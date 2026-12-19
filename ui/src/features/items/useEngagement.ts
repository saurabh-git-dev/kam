import { useEffect, useRef, useState } from "react"
import { engagedFor, isEngaged } from "./engagement"

function now(lastInput: number) {
    return isEngaged(
        Date.now(),
        lastInput,
        document.hasFocus(),
        document.visibilityState === "visible",
    )
}

/**
 * Whether the person is using the page: the window is in front and they moved the pointer, typed or scrolled with
 * the wheel in the last minute. Scrolls the page makes by itself don't count.
 */
export function useEngagement() {
    const [start] = useState(() => (document.hasFocus() ? Date.now() : 0))
    const lastInput = useRef(start)
    const [engaged, setEngaged] = useState(() => now(start))
    const current = useRef(engaged)
    useEffect(() => {
        let timer = 0
        const update = () => {
            const on = now(lastInput.current)
            current.current = on
            setEngaged(on)
            window.clearTimeout(timer)
            // Checked again when the minute since the last input is over.
            if (on)
                timer = window.setTimeout(update, lastInput.current + engagedFor - Date.now() + 50)
        }
        const input = () => {
            lastInput.current = Date.now()
            if (!current.current) update()
        }
        const events = [
            "pointermove",
            "pointerdown",
            "keydown",
            "wheel",
            "touchstart",
            "touchmove",
        ] as const
        for (const name of events)
            window.addEventListener(name, input, { passive: true, capture: true })
        window.addEventListener("focus", input)
        window.addEventListener("blur", update)
        document.addEventListener("visibilitychange", update)
        update()
        return () => {
            for (const name of events) window.removeEventListener(name, input, { capture: true })
            window.removeEventListener("focus", input)
            window.removeEventListener("blur", update)
            document.removeEventListener("visibilitychange", update)
            window.clearTimeout(timer)
        }
    }, [])
    return { engaged, lastInput }
}
