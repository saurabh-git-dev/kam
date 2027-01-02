import { useSyncExternalStore, type ReactNode } from "react"
import { createPortal } from "react-dom"

/**
 * The places in the top bar's right side that a page fills: a line about what it shows, its Pilot button, its commands
 * and its one primary button. The bar keeps their order, so every page has them in the same place.
 */
export const topBarPlaces = ["page-actions", "page-pilot", "page-commands", "page-primary"] as const
export type TopBarPlace = (typeof topBarPlaces)[number]

const shown = new Map<TopBarPlace, HTMLElement>()
const watchers = new Set<() => void>()
const watch = (changed: () => void) => {
    watchers.add(changed)
    return () => void watchers.delete(changed)
}

/** The top bar's element for a place, given to it as its ref. */
export const topBarPlace = Object.fromEntries(
    topBarPlaces.map((place) => [
        place,
        (node: HTMLElement | null) => {
            if (node) shown.set(place, node)
            else shown.delete(place)
            for (const changed of watchers) changed()
        },
    ]),
) as Record<TopBarPlace, (node: HTMLElement | null) => void>

/** Puts the page's own part into its place in the top bar. */
export function TopBarSlot({ place, children }: { place: TopBarPlace; children: ReactNode }) {
    const target = useSyncExternalStore(watch, () => shown.get(place) ?? null)
    return target && createPortal(children, target)
}
