import type { Item, Label, Person, State } from "./boardDisplay"
import type { ColumnSort, Group, Sort, ViewColumn } from "./boardSettings"

export const workflowGroups = [
    { key: "backlog", name: "Backlog", icon: "backlog", color: "#94a3b8" },
    { key: "unstarted", name: "Unstarted", icon: "circle", color: "#60a5fa" },
    { key: "started", name: "Started", icon: "progress", color: "#f59e0b" },
    { key: "completed", name: "Completed", icon: "done", color: "#22c55e" },
    { key: "cancelled", name: "Cancelled", icon: "cancel", color: "#f87171" },
]
const priorities = ["urgent", "high", "medium", "low", "none"]

// The server already sends items in manual order, and sorting keeps that order between equals.
export function sortItems(items: Item[], sort: Sort) {
    const by: Record<Exclude<Sort, "manual">, (a: Item, b: Item) => number> = {
        priority: (a, b) => priorities.indexOf(a.priority) - priorities.indexOf(b.priority),
        due: (a, b) => (a.dueDate || "9999").localeCompare(b.dueDate || "9999"),
        created: (a, b) => Date.parse(b.createdAt) - Date.parse(a.createdAt) || b.number - a.number,
        oldest: (a, b) => Date.parse(a.createdAt) - Date.parse(b.createdAt) || a.number - b.number,
        updated: (a, b) => Date.parse(b.updatedAt) - Date.parse(a.updatedAt),
        title: (a, b) => a.title.localeCompare(b.title, undefined, { numeric: true }),
    }
    return sort === "manual" ? items : items.toSorted(by[sort])
}

// Reordering within a group preserves the current status.
export function dropState(states: State[], currentId: string) {
    return states.find((s) => s.id === currentId) ?? states[0]
}

export type Column = {
    id: string
    name: string
    value: string
    items: Item[]
    states?: State[]
    icon?: string
    color?: string
    /** The column of the view this is, when the view has its own columns. */
    viewColumn?: ViewColumn
    /** A status the project added after the view's columns were set. */
    isNew?: boolean
    /** The order its items are in: its own, or the view's. */
    sort?: ColumnSort
}

/** Items of a column in its order. By status, they follow the column's statuses, then the view's order. */
export function sortColumn(items: Item[], sort: ColumnSort, states: State[], fallback: Sort) {
    if (sort !== "status") return sortItems(items, sort)
    const at = new Map(states.map((state, i) => [state.id, i]))
    return sortItems(items, fallback).toSorted(
        (a, b) => (at.get(a.stateId) ?? 0) - (at.get(b.stateId) ?? 0),
    )
}

/**
 * The columns of a view: each of its own that is shown and still has a status, then a column for each status that
 * is in none of them and was not removed, marked new. A status is in one column only, so every item has one place.
 */
export function viewColumns(
    items: Item[],
    columns: ViewColumn[],
    states: State[],
    sort: Sort,
    removed: string[] = [],
): Column[] {
    const byId = new Map(states.map((state) => [state.id, state]))
    const placed = new Set([...columns.flatMap((column) => column.states), ...removed])
    const column = (base: Omit<Column, "items">): Column => {
        const ids = new Set(base.states!.map((state) => state.id))
        const own = items.filter((item) => ids.has(item.stateId))
        return { ...base, items: sortColumn(own, base.sort ?? sort, base.states!, sort) }
    }
    return [
        ...columns.flatMap((view) => {
            const members = view.states.flatMap((id) => byId.get(id) ?? [])
            if (view.hidden || !members.length) return []
            const first = members[0]
            return [
                column({
                    id: view.id,
                    name: view.name,
                    value: view.id,
                    states: members,
                    icon: view.icon ?? first.icon,
                    color: view.color ?? first.color,
                    viewColumn: view,
                    sort: view.sort || sort,
                }),
            ]
        }),
        ...states
            .filter((state) => !placed.has(state.id))
            .map((state) =>
                column({
                    id: state.id,
                    name: state.name,
                    value: state.id,
                    states: [state],
                    icon: state.icon,
                    color: state.color,
                    isNew: true,
                    sort,
                }),
            ),
    ]
}

export function groupItems(
    items: Item[],
    group: Group,
    { states, people, labels }: { states: State[]; people: Person[]; labels: Label[] },
): Column[] {
    const column = (value: string, name: string, belongs: (item: Item) => boolean): Column => ({
        id: value || "none",
        name,
        value,
        items: items.filter(belongs),
    })
    switch (group) {
        case "stateGroup":
            return workflowGroups.flatMap(({ key, name, icon, color }) => {
                const members = states.filter((state) => state.stateGroup === key)
                if (!members.length) return []
                const ids = new Set(members.map((state) => state.id))
                return [
                    {
                        ...column(key, name, (item) => ids.has(item.stateId)),
                        states: members,
                        icon,
                        color,
                    },
                ]
            })
        case "state":
            return states.map((state) => ({
                ...column(state.id, state.name, (item) => item.stateId === state.id),
                states: [state],
                icon: state.icon,
                color: state.color,
            }))
        case "priority":
            return priorities.map((priority) =>
                column(
                    priority,
                    priority === "none"
                        ? "No priority"
                        : priority[0].toUpperCase() + priority.slice(1),
                    (item) => item.priority === priority,
                ),
            )
        case "assignee":
            return [
                ...people
                    .map((person) =>
                        column(person.id, person.name || person.email, (item) =>
                            item.assigneeIds.includes(person.id),
                        ),
                    )
                    .filter((one, index) => one.items.length || people[index].assignable),
                column("", "Unassigned", (item) => !item.assigneeIds.length),
            ]
        case "label":
            return [
                ...labels.map((label) =>
                    column(label.id, label.name, (item) => item.labelIds.includes(label.id)),
                ),
                column("", "No label", (item) => !item.labelIds.length),
            ]
        case "none":
            return [column("", "All items", () => true)]
    }
}
