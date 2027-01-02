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
