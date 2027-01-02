// The one place that lets kam's lively mark react. Its rules: at most one reaction on screen (others are dropped, not
// queued), the same reaction at most once a minute, nothing in a hidden tab, nothing when the person turned the mark
// off, and only the face changes when they asked for less motion. Features call react("inbox", play).

export const cooldownMs = 60_000
const storedKey = "kam.lively"

type Lively = { on: boolean; calm: boolean }

const reducedMotion =
    typeof matchMedia === "function" ? matchMedia("(prefers-reduced-motion: reduce)") : undefined
let on = readStored()
let personCalm = false
let current: Lively = { on, calm: !!reducedMotion?.matches }
let playing = false
const lastPlayed = new Map<string, number>()
const listeners = new Set<() => void>()

function readStored() {
    try {
        return localStorage.getItem(storedKey) !== "off"
    } catch {
        return true
    }
}

function publish() {
    const next = { on, calm: personCalm || !!reducedMotion?.matches }
    if (next.on === current.on && next.calm === current.calm) return
    current = next
    for (const listener of listeners) listener()
}
reducedMotion?.addEventListener("change", publish)

/** From the person's preferences: their switch, and their own wish for less motion. The browser keeps the switch, so
 *  the next load knows it before the preferences arrive. */
export function setLively(choice: { on: boolean; calm: boolean }) {
    on = choice.on
    personCalm = choice.calm
    try {
        localStorage.setItem(storedKey, on ? "on" : "off")
    } catch {
        // Without storage the switch still holds on this page.
    }
    publish()
}

export const livelyNow = () => current

export function subscribeLively(listener: () => void) {
    listeners.add(listener)
    return () => {
        listeners.delete(listener)
    }
}

/**
 * Plays one reaction of the given kind if the rules allow it now, and says whether it played. `play` runs the
 * mark's mood; a second reaction while it runs is dropped.
 */
export async function react(kind: string, play: () => Promise<void>, now = Date.now()) {
    if (!current.on || playing || document.hidden) return false
    const last = lastPlayed.get(kind)
    if (last !== undefined && now - last < cooldownMs) return false
    playing = true
    lastPlayed.set(kind, now)
    try {
        await play()
    } finally {
        playing = false
    }
    return true
}

/** For tests: forget what played. */
export function resetReactions() {
    playing = false
    lastPlayed.clear()
}
