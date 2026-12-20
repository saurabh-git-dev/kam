import type { WikiIndexRow } from "@kam/api"
import { useQuery, useQueryClient } from "@tanstack/react-query"
import { useRouter } from "@tanstack/react-router"
import {
    listWikiFilesOptions,
    moveWikiPageOptions,
    wikiApi,
    wikiIndexOptions,
    wikiKeys,
    wikiPageOptions,
} from "../../../shared/api/hooks/wiki"
import { useAction } from "../../../shared/api/useAction"
import { uploadFile } from "../../../shared/editor/uploadFile"
import type { Attachment } from "../../../shared/files/Attachments"

export type Entry = WikiIndexRow

/** Where the wiki's pages and files are. */
export const base = "/api/v1/wiki"

/** The page that is open: the one in the address, else the first shared page at the top. */
function openPage(pages: Entry[]) {
    const asked = new URLSearchParams(location.search).get("page")
    if (asked) return asked
    return (pages.find((p) => !p.parentId && !p.private) ?? pages.find((p) => !p.parentId))?.id
}

/** The wiki's pages, the open one with its files, and deleting, restoring, moving and files. */
export function useWiki(workspace: string) {
    const client = useQueryClient()
    const router = useRouter()
    const index = useQuery(wikiIndexOptions())
    const pages = index.data?.pages ?? []
    const byId = new Map(pages.map((p) => [p.id, p]))
    const id = openPage(pages)
    const page = useQuery({
        ...wikiPageOptions(id!),
        enabled: !!id,
        // Who writes here, and what others published meanwhile.
        refetchInterval: 20_000,
    })
    const files = useQuery({
        ...listWikiFilesOptions(id!),
        select: (rows) => rows as unknown as Attachment[],
        enabled: !!id,
    })
    const store = (file: File, replaces?: string, into?: string) =>
        uploadFile(base + "-files", file, {
            ...(into && { page: into }),
            ...(replaces && { replaces }),
        }).finally(() => void files.refetch())
    const change = useAction(
        {
            mutationFn: async ({ add = [], remove }: { add?: File[]; remove?: string }) => {
                for (const file of add) await uploadFile(base + "-files", file, { page: id! })
                if (remove) await wikiApi.removeWikiFile({ file: remove })
            },
            onSettled: (_, __, { remove }) => {
                if (remove)
                    void client.invalidateQueries({ queryKey: ["text-file", workspace, remove] })
                return files.refetch()
            },
        },
        [],
    )
    const hide = useAction(
        {
            mutationFn: (hidden: { page: string; action: "delete" | "restore" }) =>
                hidden.action === "delete"
                    ? wikiApi.deleteWikiPage({ page: hidden.page })
                    : wikiApi.restoreWikiPage({ page: hidden.page }),
        },
        [],
        async (_, hidden) => {
            const parent = byId.get(hidden.page)?.parentId
            await client.invalidateQueries({ queryKey: wikiKeys.all, exact: true })
            client.removeQueries({ queryKey: wikiKeys.page(hidden.page) })
            const next = hidden.action === "restore" ? hidden.page : parent
            router.history.push(location.pathname + (next ? "?page=" + next : ""))
        },
    )
    const move = useAction(
        {
            ...moveWikiPageOptions(),
            onSettled: () => client.invalidateQueries({ queryKey: wikiKeys.all }),
        },
        [],
    )
    return {
        index,
        pages,
        byId,
        id,
        page,
        files,
        store,
        change,
        hide,
        move,
        /** Reads every page again, after something was published or restored. */
        refresh: () => client.invalidateQueries({ queryKey: wikiKeys.all }),
        go: (to: string) => router.history.push(location.pathname + "?page=" + to),
    }
}

export type WikiState = ReturnType<typeof useWiki>
