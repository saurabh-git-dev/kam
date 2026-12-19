import type { WikiPageAnswer } from "@kam/api"

export type WikiPage = WikiPageAnswer

/** A page as someone writes it: a new one has no id yet. */
export type Draft = {
    title: string
    body: string
    id?: string
    revision?: number
    parentId?: string
    private?: boolean
}

// The same as on the server. It only stops a huge paste from freezing the editor.
export const wikiLimit = 500_000
