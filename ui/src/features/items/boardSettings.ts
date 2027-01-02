export const groupNames = {
    stateGroup: "Status group",
    state: "Status",
    custom: "Custom columns",
    priority: "Priority",
    assignee: "Assignee",
    label: "Label",
    none: "No grouping",
}
export const sortNames = {
    manual: "Manual order",
    priority: "Priority",
    due: "Due date",
    created: "Newest first",
    oldest: "Oldest first",
    updated: "Recently updated",
    title: "Title",
}
export const propertyNames = {
    state: "Status",
    priority: "Priority",
    assignee: "Assignee",
    dates: "Dates",
    labels: "Labels",
    module: "Module",
    cycle: "Cycle",
    parent: "Parent",
    blockers: "Blockers",
    children: "Sub-items",
    comments: "Comments",
    attachments: "Attachments",
    links: "Links",
    development: "Development",
}
export type Group = keyof typeof groupNames
export type Sort = keyof typeof sortNames
export type Property = keyof typeof propertyNames
/** A column's own order: any sort, or by status within a column of several. Empty follows the view's. */
export type ColumnSort = Sort | "status"
/** A column of a view: any statuses under a name, an icon and a colour. Each status is in one column of a view. */
export type ViewColumn = {
    id: string
    name: string
    icon?: string
    color?: string
    states: string[]
    hidden?: boolean
    sort?: ColumnSort
    /** The status an item dropped in from elsewhere takes; without one, the board asks. */
    defaultState?: string
}
export type Display = {
    showCancelled?: boolean
    /** The labels and the people an item has one of to show; "none" stands for items without any. */
    labels?: string[]
    assignees?: string[]
    snooze?: string
    group: Group
    sort: Sort
    hidden: Property[]
    state?: string
    cycle?: string
    module?: string
    /** Own fields of the project to show, and what each has to be: "set", "none", or a choice or person. */
    fields?: string[]
    fieldFilters?: Record<string, string>
    states?: string[]
    /** How the view groups items by status; without them, each status is a column. */
    columns?: ViewColumn[]
    /** Statuses taken out of every column: their items don't show, and no new column comes for them. */
    removed?: string[]
}

const strings = (value: unknown) =>
    Array.isArray(value) ? value.filter((one): one is string => typeof one === "string") : []

/** A list, or the one value an older version kept in its place. */
const listOrOne = (list: unknown, one: unknown) =>
    Array.isArray(list) ? strings(list) : typeof one === "string" && one ? [one] : []

const columnSorts = new Set<string>([...Object.keys(sortNames), "status"])

function readColumn(value: unknown): ViewColumn[] {
    if (!value || typeof value !== "object") return []
    const { id, name, icon, color, states, hidden, sort, defaultState } = value as Record<
        string,
        unknown
    >
    if (typeof id !== "string" || typeof name !== "string") return []
    return [
        {
            id,
            name,
            icon: typeof icon === "string" ? icon : undefined,
            color: typeof color === "string" ? color : undefined,
            states: strings(states),
            hidden: hidden === true,
            sort:
                typeof sort === "string" && columnSorts.has(sort)
                    ? (sort as ColumnSort)
                    : undefined,
            defaultState:
                typeof defaultState === "string" && defaultState ? defaultState : undefined,
        },
    ]
}

// readDisplay accepts what a saved view or this browser stored, which an older version may have written.
export function readDisplay(text: string | null | undefined): Display {
    let stored: Record<string, unknown> = {}
    try {
        stored = JSON.parse(text || "{}") ?? {}
    } catch {
        /* Start from the usual arrangement. */
    }
    const { group, sort, hidden, fields, fieldFilters, states, columns } = stored
    const ownColumns = Array.isArray(columns) ? columns.flatMap(readColumn) : []
    return {
        showCancelled: stored.showCancelled === true,
        labels: listOrOne(stored.labels, stored.label),
        assignees: listOrOne(stored.assignees, stored.assignee),
        state: typeof stored.state === "string" ? stored.state : "",
        cycle: typeof stored.cycle === "string" ? stored.cycle : "",
        module: typeof stored.module === "string" ? stored.module : "",
        snooze: stored.snooze === "snoozed" || stored.snooze === "all" ? stored.snooze : "active",
        // An older version kept a view's own columns under the Status grouping.
        group:
            (group ?? "state") === "state" && ownColumns.length
                ? "custom"
                : typeof group === "string" && Object.hasOwn(groupNames, group)
                  ? (group as Group)
                  : "state",
        sort:
            typeof sort === "string" && Object.hasOwn(sortNames, sort) ? (sort as Sort) : "manual",
        hidden: Array.isArray(hidden)
            ? hidden.filter(
                  (name): name is Property =>
                      typeof name === "string" && Object.hasOwn(propertyNames, name),
              )
            : [],
        fields: Array.isArray(fields)
            ? fields.filter((id): id is string => typeof id === "string")
            : [],
        states: strings(states),
        columns: ownColumns,
        removed: strings(stored.removed),
        fieldFilters:
            fieldFilters && typeof fieldFilters === "object"
                ? Object.fromEntries(
                      Object.entries(fieldFilters).filter(([, is]) => is && typeof is === "string"),
                  )
                : {},
    }
}

export const layouts = ["board", "list", "table", "calendar", "timeline"] as const
export type Layout = (typeof layouts)[number]
