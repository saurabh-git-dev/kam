/**
 * What a board that failed to load shows. A refresh that fails while the board is already shown keeps the board,
 * with a note and Retry: a deploy or a short network break must not take the page and the open item away. Losing
 * access still hides it.
 */
export function boardProblem(
    shown: boolean,
    error: Error | null,
): "unreachable" | "failed" | "stale" | null {
    if (!error) return null
    if (error.message === "unreachable") return "unreachable"
    return shown ? "stale" : "failed"
}
