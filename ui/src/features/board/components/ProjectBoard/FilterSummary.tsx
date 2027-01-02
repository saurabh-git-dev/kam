import { leaveUnread } from "../../hooks/useUnreadInAddress"
import { useBoard } from "../../hooks/useBoard"

export const count = (n: number) => n + (n === 1 ? " item" : " items")

/** Under the row of the views, only while the board shows the unread items of the inbox's link. */
export function FilterSummary() {
    const { loading, view, unreadOnly } = useBoard()
    if (loading || !unreadOnly) return null
    return (
        <div role="status" className="flex flex-wrap items-center gap-2 border-b px-4 py-2 text-sm">
            {view.visibleItems.length
                ? count(view.visibleItems.length) + " with unread notifications"
                : "Nothing is unread in this project"}
            <button className="text-primary-text" onClick={leaveUnread}>
                Back to the view
            </button>
        </div>
    )
}
