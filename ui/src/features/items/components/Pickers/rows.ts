/** An item that can become a parent or a sub-item, maybe of another project. */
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

/** "ATL-12": the key of an item, of this project unless it says another. */
export const rowKey = (row: Row, projectKey: string) =>
    (row.projectKey ?? projectKey) + "-" + row.number

export const found = (row: Row, projectKey: string, query: string) =>
    (rowKey(row, projectKey) + " " + row.title).toLowerCase().includes(query.trim().toLowerCase())
