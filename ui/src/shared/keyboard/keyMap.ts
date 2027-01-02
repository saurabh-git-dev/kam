import { useSyncExternalStore } from "react"
import { normalKeys } from "./keys"
import { shortcutById, shortcuts, type Shortcut } from "./shortcuts"

// The keys a person chose instead of the defaults, as {id: keys}. Kept in the browser until the person's preferences
// are on the server; whoever loads those hands them to setKeyOverrides.

const storageKey = "kam:shortcut-keys"
const listeners = new Set<() => void>()
let overrides = readStored()

function readStored(): Record<string, string> {
    try {
        const stored: unknown = JSON.parse(localStorage.getItem(storageKey) ?? "{}")
        return stored && typeof stored === "object" ? (stored as Record<string, string>) : {}
    } catch {
        return {}
    }
}

/** Replaces every override. Keys equal to the default, or for a shortcut that no longer exists, are left out. */
export function setKeyOverrides(next: Record<string, string>) {
    overrides = Object.fromEntries(
        Object.entries(next)
            .map(([id, keys]) => [id, normalKeys(keys)] as const)
            .filter(([id, keys]) => {
                const shortcut = shortcutById(id)
                return shortcut && keys && keys !== normalKeys(shortcut.keys)
            }),
    )
    if (Object.keys(overrides).length) localStorage.setItem(storageKey, JSON.stringify(overrides))
    else localStorage.removeItem(storageKey)
    for (const listener of listeners) listener()
}

export const keyOverrides = () => overrides

/** The keys a shortcut answers to now. */
export const keysOf = (id: string) => overrides[id] ?? normalKeys(shortcutById(id)?.keys ?? "")

/** Changes one shortcut's keys; without keys, back to its default. */
export function remapShortcut(id: string, keys?: string) {
    const { [id]: _, ...rest } = overrides
    setKeyOverrides(keys ? { ...rest, [id]: keys } : rest)
}

/** Whether one of the keys is the other, or starts it as a sequence. */
const overlap = (a: string, b: string) => a === b || a.startsWith(b + " ") || b.startsWith(a + " ")

/** The shortcuts that the keys would clash with, for the shortcut given. */
export function clashesOf(id: string, keys: string): Shortcut[] {
    const own = shortcutById(id)
    const wanted = normalKeys(keys)
    if (!own || !wanted) return []
    return (shortcuts as readonly Shortcut[]).filter(
        (other) =>
            other.id !== id &&
            (other.scope === own.scope || other.scope === "anywhere" || own.scope === "anywhere") &&
            overlap(keysOf(other.id), wanted),
    )
}

function subscribe(listener: () => void) {
    listeners.add(listener)
    const stored = (event: StorageEvent) => {
        if (event.key !== storageKey) return
        overrides = readStored()
        listener()
    }
    window.addEventListener("storage", stored)
    return () => {
        listeners.delete(listener)
        window.removeEventListener("storage", stored)
    }
}

/** Every override, kept up to date. */
export const useKeyOverrides = () => useSyncExternalStore(subscribe, keyOverrides)

/** A shortcut's keys now, for a tooltip or a hint. */
export function useShortcutKeys(id: string) {
    useKeyOverrides()
    return keysOf(id)
}

/** The server keeps a list of keys for each command; the web app uses the first. */
export const keysFromServer = (keys: Record<string, string[]> | undefined) =>
    Object.fromEntries(
        Object.entries(keys ?? {}).flatMap(([id, list]) => (list[0] ? [[id, list[0]]] : [])),
    )

export const keysToServer = (keys: Record<string, string>) =>
    Object.fromEntries(Object.entries(keys).map(([id, one]) => [id, [one]]))
