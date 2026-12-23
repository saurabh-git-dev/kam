/** What the comments are held at while they load and settle. */
export type Target =
    /** The end of the list, or the start of the comment `from` when what follows it is taller than the view. */
    | { at: "newest"; from?: number }
    | { at: "comment"; id: number; block: "start" | "center"; mark?: boolean }

const atEnd = 4
const above = 8

export const commentLine = (id: number) => document.getElementById("comment-" + id)

const endOf = (area: HTMLElement) => area.scrollHeight - area.clientHeight

export const isAtEnd = (area: HTMLElement) => endOf(area) - area.scrollTop <= atEnd

/** Where a comment starts in the list, with the "New" line over it. */
export function startOf(area: HTMLElement, line: HTMLElement) {
    const before = line.previousElementSibling
    const first = before?.hasAttribute("data-new-line") ? before : line
    const top = first.getBoundingClientRect().top - area.getBoundingClientRect().top
    return top + area.scrollTop - above
}

/** The scroll position that shows the target. A comment that is not there yet leaves the list at its end. */
export function placeOf(area: HTMLElement, target: Target) {
    const end = endOf(area)
    const id = target.at === "comment" ? target.id : target.from
    const line = id === undefined ? null : commentLine(id)
    if (!line) return end
    const start = startOf(area, line)
    const spare = area.clientHeight - line.offsetHeight
    const centered = target.at === "comment" && target.block === "center" && spare > 0
    return Math.max(0, Math.min(end, centered ? start + above - spare / 2 : start))
}

/** Which side of the view a comment is on, or none when some of it shows. A folded one counts as below. */
export function sideOf(area: HTMLElement, id: number): "above" | "below" | undefined {
    const line = commentLine(id)?.getBoundingClientRect()
    const view = area.getBoundingClientRect()
    if (!line || line.top >= view.bottom - above) return "below"
    return line.bottom <= view.top + above ? "above" : undefined
}
