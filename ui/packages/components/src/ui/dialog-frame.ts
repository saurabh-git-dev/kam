import * as React from "react"

const breakpoints = { sm: "40rem", md: "48rem", lg: "64rem" } as const
export type DialogBreakpoint = keyof typeof breakpoints

/** Whether the window is narrower than the breakpoint, kept up to date as it is resized or turned. */
export function useNarrowerThan(breakpoint: DialogBreakpoint | false) {
    const query = breakpoint ? `(width < ${breakpoints[breakpoint]})` : ""
    const subscribe = React.useCallback(
        (changed: () => void) => {
            if (!query) return () => {}
            const list = window.matchMedia(query)
            list.addEventListener("change", changed)
            return () => list.removeEventListener("change", changed)
        },
        [query],
    )
    return React.useSyncExternalStore(
        subscribe,
        () => !!query && window.matchMedia(query).matches,
        () => false,
    )
}

const frameOf = (node: Element) =>
    node.closest<HTMLElement>("[data-slot=dialog-content], [data-slot=alert-dialog-content]")

/**
 * Watches the dialog's surface. A dialog taller than half the screen pins its top from then on, so its header stays
 * put as its content changes. With `keepTallest`, it gives back the tallest height the surface has had, so the frame
 * doesn't shrink between steps.
 */
export function useSurface(keepTallest: boolean) {
    const observer = React.useRef<ResizeObserver | null>(null)
    const [tallest, setTallest] = React.useState(0)
    const [tall, setTall] = React.useState(false)
    const ref = React.useCallback(
        (surface: HTMLElement | null) => {
            observer.current?.disconnect()
            if (!surface) return
            observer.current = new ResizeObserver(() => {
                const height = surface.offsetHeight
                const screen = window.visualViewport?.height ?? window.innerHeight
                if (height > screen / 2) setTall(true)
                if (keepTallest) setTallest((before) => Math.max(before, height))
            })
            observer.current.observe(surface)
        },
        [keepTallest],
    )
    return [ref, tallest, tall] as const
}

/**
 * Keeps the dialog's body the one scroll container that behaves: it marks the dialog while the body is scrolled away
 * from its top or has more below (the dividers), scrolls a new error into view, and on a touch screen scrolls a
 * focused field into view once the on-screen keyboard has shrunk the screen.
 */
export function useBodyScroll() {
    const cleanup = React.useRef<() => void>(() => {})
    return React.useCallback((body: HTMLElement | null) => {
        cleanup.current()
        cleanup.current = () => {}
        if (!body) return
        const frame = frameOf(body)
        const mark = () => {
            frame?.toggleAttribute("data-body-scrolled", body.scrollTop > 0)
            frame?.toggleAttribute(
                "data-body-more",
                body.scrollTop + body.clientHeight < body.scrollHeight - 1,
            )
        }
        const sized = new ResizeObserver(mark)
        sized.observe(body)
        const changed = new MutationObserver((records) => {
            mark()
            for (const record of records)
                for (const node of record.addedNodes)
                    if (node instanceof HTMLElement) {
                        const alert = node.matches("[role=alert]")
                            ? node
                            : node.querySelector("[role=alert]")
                        alert?.scrollIntoView({ block: "nearest" })
                    }
        })
        changed.observe(body, { childList: true, subtree: true })
        const focused = (event: FocusEvent) => {
            const field = event.target
            if (!(field instanceof HTMLElement) || !window.matchMedia("(pointer: coarse)").matches)
                return
            const reveal = () => field.scrollIntoView({ block: "nearest" })
            window.visualViewport?.addEventListener("resize", reveal, { once: true })
            setTimeout(reveal, 350)
        }
        body.addEventListener("scroll", mark, { passive: true })
        body.addEventListener("focusin", focused)
        mark()
        cleanup.current = () => {
            sized.disconnect()
            changed.disconnect()
            body.removeEventListener("scroll", mark)
            body.removeEventListener("focusin", focused)
            frame?.removeAttribute("data-body-scrolled")
            frame?.removeAttribute("data-body-more")
        }
    }, [])
}

/** Whether a title runs past its two lines, so the whole of it goes in a tooltip. */
export function useClamped<T extends HTMLElement>() {
    const [clamped, setClamped] = React.useState(false)
    const observer = React.useRef<ResizeObserver | null>(null)
    const ref = React.useCallback((node: T | null) => {
        observer.current?.disconnect()
        if (!node) return
        observer.current = new ResizeObserver(() =>
            setClamped(node.scrollHeight > node.clientHeight + 1),
        )
        observer.current.observe(node)
    }, [])
    return [ref, clamped] as const
}
