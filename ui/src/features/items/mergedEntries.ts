type Change = { id: number; at: string; field: string; via: string }
type Event = { id: number; at: string; completed: boolean }

/**
 * One merge is one entry: the status change that the host's bot made takes the pull request that completed it, and
 * that pull request's own entry goes. They are written in one go, so they lie within a minute of each other. Someone
 * who can't open the repository gets no development entry, and the change says only that a pull request was merged.
 */
export function foldMerges<E extends Event>(history: Change[], events: E[]) {
    const merged = new Map<number, E>()
    const folded = new Set<number>()
    for (const change of history) {
        if (change.via !== "merge" || change.field !== "state") continue
        const at = Date.parse(change.at)
        let best: E | undefined
        for (const event of events) {
            const apart = Math.abs(Date.parse(event.at) - at)
            if (!event.completed || folded.has(event.id) || apart > 60_000) continue
            if (!best || apart < Math.abs(Date.parse(best.at) - at)) best = event
        }
        if (best) {
            merged.set(change.id, best)
            folded.add(best.id)
        }
    }
    return { merged, folded }
}

/**
 * The pull request of each comment the host's bot wrote on a merge: the merge closest to it, within a minute. The
 * comment itself names no repository, so the pull request comes from the viewer's own development entries, which
 * hold only what they may open. It needs no status change, so every view of the comments finds the same one.
 */
export function mergeComments<E extends Event>(comments: Change[], events: E[]) {
    const found = new Map<number, E>()
    for (const comment of comments) {
        if (comment.via !== "merge" || comment.field !== "comment") continue
        const at = Date.parse(comment.at)
        let best: E | undefined
        for (const event of events) {
            const apart = Math.abs(Date.parse(event.at) - at)
            if (!event.completed || apart > 60_000) continue
            if (!best || apart < Math.abs(Date.parse(best.at) - at)) best = event
        }
        if (best) found.set(comment.id, best)
    }
    return found
}

/** The bot's merge comment, "PR merged: [#12](address)", as its words and the link that follows them. */
export function mergeComment(text: string) {
    const found = /^(.*?):?\s*\[([^\]\n]*)\]\(([^)\s]*)\)\.?\s*$/.exec(text)
    if (!found) return { words: text.replace(/\.\s*$/, ""), label: "", href: "" }
    return { words: found[1], label: found[2], href: found[3] }
}
