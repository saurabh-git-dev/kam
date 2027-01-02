import { productName } from "../../../shared/lib/product"
import { useState, type DragEvent } from "react"
import { confirm } from "../../../shared/lib/confirm"
import type { Entry, WikiState } from "./useWiki"

/** What a dragged page carries, so nothing else dropped on the list moves a page. */
export const dragged = "application/x-kam-wiki-page"

type To = { parentId?: string; private: boolean }

/** The pages whose title holds the words, and the pages above them, so each match keeps its place in the tree. */
function matching(pages: Entry[], byId: Map<string, Entry>, words: string) {
    const shown = new Set<string>()
    for (const page of pages) {
        if (!page.title.toLowerCase().includes(words)) continue
        for (let at: Entry | undefined = page; at && !shown.has(at.id);) {
            shown.add(at.id)
            at = at.parentId ? byId.get(at.parentId) : undefined
        }
    }
    return shown
}

export function useWikiTree({ pages, byId, move, index }: WikiState) {
    const [closed, setClosed] = useState<Set<string>>(new Set())
    const [over, setOver] = useState("")
    const [filter, setFilter] = useState("")
    const words = filter.trim().toLowerCase()
    const shown = words ? matching(pages, byId, words) : null
    const children = new Map<string | null, Entry[]>()
    for (const entry of pages) {
        if (shown && !shown.has(entry.id)) continue
        const siblings = children.get(entry.parentId) ?? []
        siblings.push(entry)
        children.set(entry.parentId, siblings)
    }
    const toggle = (key: string) =>
        setClosed((old) => {
            const next = new Set(old)
            if (next.has(key)) next.delete(key)
            else next.add(key)
            return next
        })

    function place(page: string, to: To) {
        const entry = byId.get(page)
        if (!entry || move.isPending || page === to.parentId) return
        if (entry.private === to.private && (entry.parentId ?? undefined) === to.parentId) return
        const under = children.has(page) ? " and the pages under it" : ""
        const go = () => {
            if (to.parentId)
                setClosed((old) => new Set([...old].filter((one) => one !== to.parentId)))
            move.mutate({ page, body: { parentId: to.parentId, private: to.private } })
        }
        if (entry.private === to.private) return go()
        const named = "“" + entry.title + "”" + under
        confirm(
            to.private
                ? {
                      title: "Move " + named + " to Private?",
                      about: "Only you can open it then.",
                      action: "Move",
                  }
                : {
                      title: "Share " + named + ` with everyone in this ${productName}?`,
                      about: "Its files and an unpublished draft too. Earlier versions stay private.",
                      action: "Share",
                  },
            go,
        )
    }

    function target(key: string, to: To) {
        if (!index.data?.canEdit) return {}
        return {
            "data-over": over === key || undefined,
            onDragOver: (event: DragEvent) => {
                if (!event.dataTransfer.types.includes(dragged)) return
                event.preventDefault()
                event.stopPropagation()
                if (over !== key) setOver(key)
            },
            onDragLeave: (event: DragEvent) => {
                if (!event.currentTarget.contains(event.relatedTarget as Node | null)) setOver("")
            },
            onDrop: (event: DragEvent) => {
                const page = event.dataTransfer.getData(dragged)
                setOver("")
                if (!page) return
                event.preventDefault()
                event.stopPropagation()
                place(page, to)
            },
        }
    }

    return {
        children,
        filter,
        /** Filters the tree by title, and opens the pages above each match. */
        setFilter(next: string) {
            setFilter(next)
            const found = next.trim() ? matching(pages, byId, next.trim().toLowerCase()) : null
            if (found) setClosed((old) => new Set([...old].filter((one) => !found.has(one))))
        },
        /** Nothing matches the filter. */
        empty: !!shown && shown.size === 0,
        isOpen: (id: string) => !closed.has(id),
        toggle,
        place,
        target,
        dragEnd: () => setOver(""),
    }
}

export type WikiTree = ReturnType<typeof useWikiTree>
