import { useQueryClient } from "@tanstack/react-query"
import { useState } from "react"
import { authKeys } from "../../../shared/api/hooks/auth"
import type { Spot } from "../../../shared/editor/EditorTools"
import { needsMarkdown } from "../../../shared/editor/TextEditor"
import { keepDraft, readDraft } from "../../../shared/lib/drafts"
import { usePerPage } from "../../../shared/lib/perPage"
import type { Draft } from "../types"
import { base, type WikiState } from "./useWiki"

type Writing = { start: Draft; at?: Spot; markdown?: boolean; together?: boolean }

// Kept apart, so a private draft never ends up in a shared page.
export const newPage = (personal?: boolean) => (personal ? "new-private" : "new")

/** Writing a page: a new one, the open one alone or together, its versions, and a draft kept in this browser. */
export function useWikiWriting({ id, page, index }: WikiState) {
    const client = useQueryClient()
    const me = client.getQueryData<{ email: string }>(authKeys.me())?.email ?? ""
    const keyFor = (name = "new") => me + ":" + base + "/" + name
    // A draft stays in this browser, so going to another page only closes the editor.
    const [writing, setWriting] = usePerPage<Writing | null>(id, null)
    const [versions, setVersions] = usePerPage(id, false)
    const [, refresh] = useState(0)
    return {
        writing,
        setWriting,
        versions,
        setVersions,
        keyFor,
        /** A draft of the open page from this browser, when nobody is writing it here. */
        kept: !writing && id && index.data?.canEdit ? readDraft<Draft>(keyFor(id)) : null,
        start(parentId?: string, personal = false) {
            setWriting({
                start: {
                    title: "",
                    body: "",
                    ...readDraft<Draft>(keyFor(newPage(personal))),
                    parentId,
                    private: personal,
                },
            })
        },
        edit(at?: Spot, markdown?: boolean) {
            const current = page.data
            if (!current) return
            const own = readDraft<Draft>(keyFor(current.id))
            // Markdown itself, and a draft from this browser, are for one person.
            setWriting({
                start: own ?? current,
                at,
                markdown,
                together: !own && !markdown && !needsMarkdown(current.body),
            })
        },
        discard() {
            keepDraft(keyFor(id))
            refresh((n) => n + 1)
        },
    }
}

export type WikiWriting = ReturnType<typeof useWikiWriting>
