/** How long after the last pointer, key or wheel input someone still counts as using the page. */
export const engagedFor = 60_000

/** How soon after an input a scroll counts as the person's own, not one the page made. */
const ownScrollFor = 1_000

/** Someone is engaged while the window is in front and they used it in the last minute. */
export function isEngaged(
    now: number,
    lastInput: number,
    focused: boolean,
    visible: boolean,
): boolean {
    return focused && visible && lastInput > 0 && now - lastInput < engagedFor
}

/** A scroll right after the person's own input is theirs; the panel scrolling to a new comment is not. */
export function isOwnScroll(now: number, lastInput: number): boolean {
    return lastInput > 0 && now - lastInput < ownScrollFor
}

/** The share of a comment that must be on screen for a scroll past it to count as reading it. */
export function readOnScreen(
    top: number,
    bottom: number,
    areaTop: number,
    areaBottom: number,
): boolean {
    const height = bottom - top
    if (height <= 0) return false
    const shown = Math.min(bottom, areaBottom) - Math.max(top, areaTop)
    return shown >= Math.min(height, areaBottom - areaTop) * 0.6
}

/**
 * Which unread comments a moment of attention reads: the one under the pointer, or the ones on screen after the
 * person's own scroll. Nothing is read while they aren't engaged.
 */
export function commentsRead({
    unread,
    hovered,
    onScreen,
    engaged,
    ownScroll,
}: {
    unread: number[]
    hovered?: number
    onScreen: number[]
    engaged: boolean
    ownScroll: boolean
}): number[] {
    if (!engaged) return []
    const read = new Set<number>()
    if (hovered !== undefined && unread.includes(hovered)) read.add(hovered)
    if (ownScroll) for (const id of onScreen) if (unread.includes(id)) read.add(id)
    return [...read]
}
