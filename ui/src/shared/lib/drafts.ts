// Text that has not reached kam yet, kept in this browser so a closed tab or lost connection does not lose it.
const start = "kam.draft:"
/**
 * A full or blocked store only means there is no copy. Without `value` the draft goes, as with removeDraft.
 * With `minutes`, the copy is gone after that time, also when nobody asks for it again.
 */
export function saveDraft(key: string, value?: object, minutes?: number) {
    try {
        const until = minutes && Date.now() + minutes * 60_000
        if (value)
            localStorage.setItem(start + key, JSON.stringify({ ...value, at: Date.now(), until }))
        else localStorage.removeItem(start + key)
    } catch {}
}
export function removeDraft(key: string) {
    saveDraft(key)
}
export function readDraft<T extends object>(key: string): (T & { at: number }) | null {
    try {
        const kept = JSON.parse(localStorage.getItem(start + key) ?? "null")
        return kept?.until < Date.now() ? null : kept
    } catch {
        return null
    }
}
/** What comes after `prefix` in the keys of drafts that can still be read. */
export function draftsOf(prefix: string) {
    return allKeys()
        .filter((key) => key.startsWith(prefix) && readDraft(key))
        .map((key) => key.slice(prefix.length))
}
/** Removes the copies whose time is over. Such text can be private, so it does not wait for the next visit to its page. */
export function dropOldDrafts() {
    for (const key of allKeys()) if (readDraft(key) === null) removeDraft(key)
}
function allKeys() {
    try {
        return Object.keys(localStorage)
            .filter((key) => key.startsWith(start))
            .map((key) => key.slice(start.length))
    } catch {
        return []
    }
}
export function removeDrafts() {
    for (const key of Object.keys(localStorage))
        if (key.startsWith(start)) localStorage.removeItem(key)
}
