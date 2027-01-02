import { useSyncExternalStore } from "react"

// Tailwind's md breakpoint: below it the item panel is one column. A page without media queries (jsdom) is wide.
const narrow = () =>
    typeof matchMedia === "function" ? matchMedia("(max-width: 767.98px)") : undefined

function watch(change: () => void) {
    const query = narrow()
    query?.addEventListener("change", change)
    return () => query?.removeEventListener("change", change)
}

/** Whether the item panel is on a phone: one scroll, with the properties under the feed and fewer header buttons. */
export const useNarrowPanel = () =>
    useSyncExternalStore(
        watch,
        () => !!narrow()?.matches,
        () => false,
    )
