import type { CharacterHandle } from "@kam/ui/kam-character"

// The logo's eyes follow the pointer anywhere on the page. After 4 s without a move, or when the pointer leaves the
// window, they look ahead again and blink slowly. One listener serves every logo on the page.

const restAfterMs = 4000
const followers = new Set<CharacterHandle>()
let rested = true
let lastMove = 0
let pending: PointerEvent | undefined
let restTimer: ReturnType<typeof setInterval> | undefined

function aim(x: number, y: number) {
    for (const handle of followers) {
        const critter = handle.critter()
        if (!critter || critter.busy || !critter.host.isConnected) continue
        const box = critter.host.getBoundingClientRect()
        const dx = x - (box.left + box.width * 0.6)
        const dy = y - (box.top + box.height * 0.45)
        const distance = Math.max(120, Math.hypot(dx, dy))
        critter.look(dx / distance, dy / distance)
    }
}

export function restEyes() {
    rested = true
    for (const handle of followers) {
        const critter = handle.critter()
        if (!critter || critter.busy) continue
        critter.look(0, 0)
        void critter.blink(420)
    }
}

function moved(event: PointerEvent) {
    lastMove = performance.now()
    rested = false
    if (pending) {
        pending = event
        return
    }
    pending = event
    requestAnimationFrame(() => {
        if (pending && !document.hidden) aim(pending.clientX, pending.clientY)
        pending = undefined
    })
}

function checkRest() {
    if (!rested && performance.now() - lastMove > restAfterMs) restEyes()
}

/** Makes the logo's eyes follow the pointer until the returned function is called. */
export function followPointer(handle: CharacterHandle) {
    followers.add(handle)
    if (followers.size === 1) {
        addEventListener("pointermove", moved, { passive: true })
        document.documentElement.addEventListener("mouseleave", restEyes)
        restTimer = setInterval(checkRest, 500)
    }
    return () => {
        followers.delete(handle)
        if (followers.size) return
        removeEventListener("pointermove", moved)
        document.documentElement.removeEventListener("mouseleave", restEyes)
        clearInterval(restTimer)
    }
}
