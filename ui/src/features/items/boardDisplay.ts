export type Item = {
    projectKey?: undefined
    writable?: undefined
    parentRestricted?: boolean
    id: string
    blockerIds?: string[]
    commentCount?: number
    attachmentCount?: number
    linkCount?: number
    parentId: string | null
    snoozedUntil: string | null
    number: number
    priority: string
    assignedToMe: boolean
    moduleId: string | null
    cycleId: string | null
    title: string
    stateId: string
    startDate: string
    dueDate: string
    createdAt: string
    updatedAt: string
    archivedAt: string | null
    assigneeIds: string[]
    labelIds: string[]
}
export type State = {
    id: string
    name: string
    position?: number
    color?: string
    icon?: string
    defaultKey?: string
    stateGroup?: string
    aliases?: string[]
}
export type ExternalItem = Pick<
    Item,
    | "id"
    | "number"
    | "title"
    | "archivedAt"
    | "stateId"
    | "parentRestricted"
    | "parentId"
    | "priority"
    | "startDate"
    | "dueDate"
> & {
    projectKey: string
    statusName: string
    stateGroup: string
    icon: string
    color: string
    writable: boolean
    assignees: string[]
}
export type RelatedItem = Item | ExternalItem
export function referenceState(row: RelatedItem, states: State[]): State | undefined {
    if (row.projectKey !== undefined)
        return {
            id: row.stateId,
            name: row.statusName,
            stateGroup: row.stateGroup,
            icon: row.icon,
            color: row.color,
        }
    return states.find((s) => s.id === row.stateId)
}
export type Person = {
    id: string
    name: string
    email: string
    assignable: boolean
    bot?: boolean
    readOnly?: string
}
export type Label = State & { color: string }

export * from "./boardDays"
export * from "./boardGroups"
export * from "./boardSettings"
