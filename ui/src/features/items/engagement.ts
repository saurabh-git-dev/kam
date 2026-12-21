/** How long after the last pointer, key or wheel input someone still counts as using the page. */
export const engagedFor = 60_000

/** Someone is engaged while the window is in front and they used it in the last minute. */
export function isEngaged(
    now: number,
    lastInput: number,
    focused: boolean,
    visible: boolean,
): boolean {
    return focused && visible && lastInput > 0 && now - lastInput < engagedFor
}

/** The share of a comment that must be on screen to count as being read. */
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

/** How long a comment is on screen before it counts as read. */
export const commentReadFor = 1_000

/** How long other changes show in the open item before they count as read. */
export const changeReadFor = 2_000

/**
 * Adds `passed` milliseconds to the comments on screen and forgets the others. Returns those that have been there long
 * enough to be read.
 */
export function readByNow(shown: Map<number, number>, onScreen: number[], passed: number) {
    for (const id of shown.keys()) if (!onScreen.includes(id)) shown.delete(id)
    for (const id of onScreen) shown.set(id, (shown.get(id) ?? 0) + passed)
    return onScreen.filter((id) => (shown.get(id) ?? 0) >= commentReadFor)
}
