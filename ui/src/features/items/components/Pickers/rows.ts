export type Row = {
    projectKey?: string
    writable?: boolean
    parentRestricted?: boolean
    id: string
    parentId: string | null
    archivedAt: string | null
    title: string
    number: number
}

export const rowKey = (row: Row, projectKey: string) =>
    (row.projectKey ?? projectKey) + "-" + row.number

export const inProject = (row: Row, projectKey: string) =>
    (row.projectKey ?? projectKey) === projectKey

/** The items that may become a sub-item: not the item or one above it, nor one that is in another project or can't change. */
export function candidates<R extends Row>(items: R[], projectKey: string, id: string) {
    const byId = new Map(items.map((row) => [row.id, row]))
    const excluded = new Set<string>()
    let cursor: string | null = id
    while (cursor && !excluded.has(cursor)) {
        excluded.add(cursor)
        cursor = byId.get(cursor)?.parentId ?? null
    }
    return items.filter(
        (row) =>
            inProject(row, projectKey) &&
            row.writable !== false &&
            !row.archivedAt &&
            !row.parentRestricted &&
            row.parentId !== id &&
            !excluded.has(row.id),
    )
}
