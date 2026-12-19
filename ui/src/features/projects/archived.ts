import { useSyncExternalStore } from "react"

// Archived projects that someone still wants in their menu. Only this browser knows.
const key = "kam.archived-projects-shown"
const watching = new Set<() => void>()

function read() {
    try {
        return localStorage.getItem(key) ?? ""
    } catch {
        return ""
    }
}

function watch(changed: () => void) {
    watching.add(changed)
    addEventListener("storage", changed)
    return () => {
        watching.delete(changed)
        removeEventListener("storage", changed)
    }
}

export function useShownArchived() {
    const ids = useSyncExternalStore(watch, read).split(" ").filter(Boolean)
    return {
        isShown: (id: string) => ids.includes(id),
        show(id: string, on: boolean) {
            try {
                localStorage.setItem(
                    key,
                    [...ids.filter((one) => one !== id), ...(on ? [id] : [])].join(" "),
                )
            } catch {
                /* Storage can be blocked. */
            }
            for (const changed of watching) changed()
        },
    }
}
