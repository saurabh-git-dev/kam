import { useState } from "react"

type Kept<T> = { page: string | undefined; value: T }
/** What was kept for `page`, or `start` when it was kept for another one. */
export function forPage<T>(kept: Kept<T>, page: string | undefined, start: T) {
    return kept.page === page ? kept.value : start
}
/**
 * State that starts again on another page, in the same render that shows it. An effect that resets it comes a
 * render late, and in that render the new page would be shown with the old page's state.
 */
export function usePerPage<T>(page: string | undefined, start: T) {
    const [kept, setKept] = useState<Kept<T>>({ page, value: start })
    return [forPage(kept, page, start), (value: T) => setKept({ page, value })] as const
}
