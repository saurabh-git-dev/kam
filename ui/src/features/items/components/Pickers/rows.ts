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

export const found = (row: Row, projectKey: string, query: string) =>
    (rowKey(row, projectKey) + " " + row.title).toLowerCase().includes(query.trim().toLowerCase())
