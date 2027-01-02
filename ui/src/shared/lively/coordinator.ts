// The one place that lets kam's lively mark react. Its rules: at most one reaction on screen (others are dropped, not
// queued, unless they ask to wait their turn), the same reaction at most once a minute, nothing in a hidden tab, nothing when the person turned the mark
// off, and only the face changes when they asked for less motion. Features call react("inbox", play).

export const cooldownMs = 60_000
const storedKey = "kam.lively"

type Lively = { on: boolean; calm: boolean }

const reducedMotion =
    typeof matchMedia === "function" ? matchMedia("(prefers-reduced-motion: reduce)") : undefined
// A browser without Web Animations (or a test's page) keeps the still mark, as if the switch were off.
const canAnimate = () =>
    typeof Element === "function" && typeof Element.prototype.animate === "function"
let on = readStored()
let personCalm = false
let current: Lively = { on: on && canAnimate(), calm: !!reducedMotion?.matches }
let playing: Promise<void> | undefined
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
    const next = { on: on && canAnimate(), calm: personCalm || !!reducedMotion?.matches }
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
 * mark's mood; a second reaction while it runs is dropped, or with `waits` plays after it (news that matters more,
 * such as a failed save after a cheer).
 */
export async function react(
    kind: string,
    play: () => Promise<void>,
    { now = Date.now(), waits = false }: { now?: number; waits?: boolean } = {},
) {
    if (waits) for (let ahead = playing; ahead; ahead = playing) await ahead
    if (!current.on || playing || document.hidden) return false
    const last = lastPlayed.get(kind)
    if (last !== undefined && now - last < cooldownMs) return false
    lastPlayed.set(kind, now)
    const run = play().finally(() => {
        playing = undefined
    })
    playing = run.catch(() => {})
    await run
    return true
}

/** For tests: forget what played. */
export function resetReactions() {
    playing = undefined
    lastPlayed.clear()
}
