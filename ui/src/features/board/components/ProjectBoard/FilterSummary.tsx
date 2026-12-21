import { Chip, Priority } from "../../../items/WorkUI"
import { leaveUnread } from "../../hooks/useUnreadFilter"
import { useBoard } from "../../hooks/useBoardContext"

export const count = (n: number) => n + (n === 1 ? " item" : " items")

/** What the filters let through, what they are, and a way to clear them. Only there while something is filtered. */
export function FilterSummary() {
    const { loading, view, filters, display, data, resetFilters, unreadOnly } = useBoard()
    const { labelFilters, assigneeFilters, pickedStates, cycleFilter, moduleFilter } = view
    const { search, onlyMine, priority } = filters
    const active =
        labelFilters.length > 0 ||
        assigneeFilters.length > 0 ||
        pickedStates.size > 0 ||
        !!cycleFilter ||
        !!moduleFilter ||
        !!search ||
        onlyMine ||
        !!priority ||
        display.snooze !== "active" ||
        (!view.visibleItems.length && view.allItems.length > 0)
    if (!loading && unreadOnly)
        return (
            <div
                role="status"
                className="flex flex-wrap items-center gap-2 border-b px-4 py-2 text-xs"
            >
                {view.visibleItems.length
                    ? count(view.visibleItems.length) + " with unread notifications"
                    : "Nothing is unread in this project"}
                <button className="text-accent" onClick={leaveUnread}>
                    Back to the view
                </button>
            </div>
        )
    if (loading || !active) return null
    const { olderTotal } = view
    const lists = [
        [assigneeFilters.join(","), "Unassigned", view.assignable],
        [cycleFilter, "No cycle", data.cycles],
        [moduleFilter, "No module", data.modules],
    ] as const
    return (
        <div className="flex flex-wrap items-center gap-2 border-b px-4 py-2 text-xs">
            <span>
                {count(view.visibleItems.length + olderTotal)} match
                {olderTotal > 0 && " · " + olderTotal.toLocaleString() + " older not shown"}
            </span>
            {labelFilters.length > 0 && (
                <span className="flex flex-wrap items-center gap-1">
                    {labelFilters.length > 1 && "Any of:"}
                    {labelFilters.map((id) => {
                        const label = data.labels.find((one) => one.id === id)
                        return label ? (
                            <Chip key={id} entry={label} />
                        ) : (
                            <span key={id}>No label</span>
                        )
                    })}
                </span>
            )}
            {pickedStates.size > 0 && (
                <span className="flex flex-wrap items-center gap-1">
                    Status:
                    {data.states
                        .filter((one) => pickedStates.has(one.id))
                        .map((one) => (
                            <Chip key={one.id} entry={one} />
                        ))}
                </span>
            )}
            {lists.map(([value, none, list], at) => {
                if (!value) return null
                const names = value.split(",").map((id) => {
                    const one: { name: string; email?: string } | undefined = list.find(
                        (entry) => entry.id === id,
                    )
                    return id === "none" ? none : one?.name || one?.email
                })
                return <span key={at}>{names.join(" or ")}</span>
            })}
            {priority && <Priority value={priority} />} {onlyMine && "Assigned to me"}{" "}
            {display.snooze === "snoozed" && "Snoozed"}
            <button className="text-accent" onClick={resetFilters}>
                Show all items
            </button>
        </div>
    )
}
