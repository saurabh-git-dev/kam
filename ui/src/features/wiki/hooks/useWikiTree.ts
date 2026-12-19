import { useState, type DragEvent } from "react"
import { confirm } from "../../../shared/lib/confirm"
import type { Entry, WikiState } from "./useWiki"

/** What a dragged page carries, so nothing else dropped on the list moves a page. */
export const dragged = "application/x-kam-wiki-page"

type To = { parentId?: string; private: boolean }

/** The pages as a tree, which ones are folded, and moving a page by dragging it or from its menu. */
export function useWikiTree({ pages, byId, move, index }: WikiState) {
    const [closed, setClosed] = useState<Set<string>>(new Set())
    const [over, setOver] = useState("")
    const children = new Map<string | null, Entry[]>()
    for (const entry of pages) {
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

    /** Moves a page under another one, or to the top of the private or shared pages. */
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
                      title: "Share " + named + " with everyone in this workspace?",
                      about: "Its files and an unpublished draft too. Earlier versions stay private.",
                      action: "Share",
                  },
            go,
        )
    }

    /** A place in the list where a page can be dropped. */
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
        isOpen: (id: string) => !closed.has(id),
        toggle,
        place,
        target,
        dragEnd: () => setOver(""),
    }
}

export type WikiTree = ReturnType<typeof useWikiTree>
