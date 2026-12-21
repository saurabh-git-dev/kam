export const engagedFor = 60_000

export function isEngaged(
    now: number,
    lastInput: number,
    focused: boolean,
    visible: boolean,
): boolean {
    return focused && visible && lastInput > 0 && now - lastInput < engagedFor
}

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

export const commentReadFor = 1_000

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
