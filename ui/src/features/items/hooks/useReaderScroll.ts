import { useEffect, useRef, type RefObject } from "react"

// Long, because a slow page notices a scroll well after the input for it.
const movesFor = 1500
const editable = "input,textarea,select,[contenteditable=true]"
// Opens a part of the text, unlike the buttons of a menu.
const fold = "[aria-expanded]:not([aria-haspopup])"

/**
 * Tells when the reader moves a list, and not when the page does. `scrolled` runs on each step of their scroll. `held`
 * runs when they open or write something in the list, which must not be moved under them.
 */
export function useReaderScroll(
    feed: RefObject<HTMLDivElement | null>,
    active: boolean,
    on: { scrolled: () => void; held: () => void },
) {
    const latest = useRef(on)
    useEffect(() => {
        latest.current = on
    })
    useEffect(() => {
        const area = feed.current
        if (!active || !area) return
        const stop = new AbortController()
        const listen = { passive: true, signal: stop.signal }
        // A scroll belongs to the reader when their input or the last step of their scroll was just before it.
        let until = 0
        let dragging = false
        const move = () => (until = Date.now() + movesFor)
        area.addEventListener("wheel", move, listen)
        area.addEventListener("touchmove", move, listen)
        area.addEventListener(
            "keydown",
            (event) => {
                if (!(event.target as HTMLElement).closest(editable)) move()
            },
            listen,
        )
        // The scrollbar belongs to the list itself, not to anything in it.
        area.addEventListener(
            "pointerdown",
            (event) => {
                dragging = event.target === area || event.button === 1
            },
            listen,
        )
        window.addEventListener("pointerup", () => (dragging = false), listen)
        area.addEventListener(
            "scroll",
            () => {
                if (!dragging && Date.now() > until) return
                move()
                latest.current.scrolled()
            },
            listen,
        )
        area.addEventListener(
            "focusin",
            (event) => {
                if ((event.target as HTMLElement).closest(editable)) latest.current.held()
            },
            listen,
        )
        area.addEventListener(
            "click",
            (event) => {
                if ((event.target as HTMLElement).closest(fold)) latest.current.held()
            },
            { ...listen, capture: true },
        )
        return () => stop.abort()
    }, [feed, active])
}
