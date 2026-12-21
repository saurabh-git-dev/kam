// Work items, on the generated client (ATL-225).
import {
    ItemsApi,
    type CommentInput,
    type EditCommentInput,
    type MoveToProjectInput,
    type PreviewLinkInput,
    type ReactInput,
} from "@kam/api"
import { infiniteQueryOptions, mutationOptions, queryOptions } from "@tanstack/react-query"
import { configuration } from "../client"

export const itemsApi = /* @__PURE__ */ new ItemsApi(configuration)

/** The address of an item, which its pages use to name it in keys: /api/v1/projects/ATL/items/<id>. */
export const itemURL = (key: string, item: string) =>
    "/api/v1/projects/" + encodeURIComponent(key) + "/items/" + item

/** The project key and the item of such an address. */
export function itemAt(url: string): { key: string; item: string } {
    const [, key = "", item = ""] = /\/projects\/([^/]+)\/items\/([^/?]+)/.exec(url) ?? []
    return { key: decodeURIComponent(key), item }
}

export const itemKeys = {
    /** Without an address: every item that is open. */
    detail: (url?: string) =>
        url === undefined ? (["detail"] as const) : (["detail", url] as const),
    relationItems: (workspace: string, key: string, search: string) =>
        ["board", workspace, key, "relation-items", search] as const,
    linkPreview: (workspace: string, url: string) => ["link-preview", workspace, url] as const,
    referenceSearch: (workspace: string, query: string) =>
        ["item-reference-search", workspace, query] as const,
    search: (workspace: string, words: string) => ["search", workspace, words] as const,
}

/** Items and wiki pages of every project the person can open, for the words. */
export const searchOptions = (workspace: string, words: string) =>
    queryOptions({
        queryKey: itemKeys.search(workspace, words),
        queryFn: ({ signal }) => itemsApi.searchItems({ q: words }, { signal }),
    })

/** Everything about one item, by its address. */
export const itemDetailsOptions = (url: string) =>
    queryOptions({
        queryKey: itemKeys.detail(url),
        queryFn: ({ signal }) => itemsApi.itemDetails(itemAt(url), { signal }),
    })

/** Tells kam that the person opened the item, which reads its changes but not its comments. */
export const viewItemOptions = (at: { key: string; item: string }) =>
    mutationOptions({
        mutationFn: () =>
            itemsApi.viewItem(at).catch((problem: unknown) => {
                throw new Error("Could not mark the changes as read. They stay unread.", {
                    cause: problem,
                })
            }),
        retry: 2,
    })

/** Items of other projects that can be related to one of this project, for what was typed. */
export const relationItemsOptions = (workspace: string, key: string, search: string) =>
    queryOptions({
        queryKey: itemKeys.relationItems(workspace, key, search),
        queryFn: async ({ signal }) =>
            (await itemsApi.relationItems({ key, search }, { signal })).items,
    })

/** Work items whose key or title has what was typed, for a # in a text. */
export const itemReferencesOptions = (workspace: string, query: string) =>
    queryOptions({
        queryKey: itemKeys.referenceSearch(workspace, query),
        queryFn: async ({ signal }) =>
            (await itemsApi.itemReferences({ q: query }, { signal })).items,
    })

/** What a web address shows: its title, text and picture. kam only opens public sites. A preview waits 10 s. */
export const previewLinkOptions = (workspace: string, url: string) =>
    queryOptions({
        queryKey: itemKeys.linkPreview(workspace, url),
        queryFn: ({ signal }) =>
            itemsApi.previewLink(
                { body: { url } satisfies PreviewLinkInput },
                { signal: AbortSignal.any([signal, AbortSignal.timeout(10_000)]) },
            ),
    })

/** A new comment on the item at this address. */
export const commentOptions = (url: string) =>
    mutationOptions({
        mutationFn: (body: CommentInput) => itemsApi.comment({ ...itemAt(url), body }),
    })

export const editCommentOptions = (url: string) =>
    mutationOptions({
        mutationFn: ({ comment, body }: { comment: number; body: EditCommentInput }) =>
            itemsApi.editComment({ ...itemAt(url), comment: String(comment), body }),
    })

/** Where the item may move and, for one project, what it would take there (ATL-268). */
export const moveOptions = (url: string, to: string) =>
    queryOptions({
        queryKey: [...itemKeys.detail(url), "move", to] as const,
        queryFn: ({ signal }) =>
            itemsApi.moveOptions({ ...itemAt(url), to: to || undefined }, { signal }),
    })

/** Moves the item to another project, where it gets a new key. */
export const moveToProjectOptions = (url: string) =>
    mutationOptions({
        mutationFn: (body: MoveToProjectInput) => itemsApi.moveToProject({ ...itemAt(url), body }),
    })

/** Puts the person's emoji on a comment of the item at this address, or takes it off. */
/** The item's threads, a page at a time from the newest. Under the item's key, so what changes it reads them again. */
export const itemCommentsOptions = (url: string) =>
    infiniteQueryOptions({
        queryKey: [...itemKeys.detail(url), "comments"] as const,
        queryFn: ({ signal, pageParam }) =>
            itemsApi.itemComments({ ...itemAt(url), before: pageParam || undefined }, { signal }),
        initialPageParam: 0,
        getNextPageParam: (last) => last.next || undefined,
    })

/** The item's log, a page at a time from the newest. */
export const itemActivitiesOptions = (url: string) =>
    infiniteQueryOptions({
        queryKey: [...itemKeys.detail(url), "activities"] as const,
        queryFn: ({ signal, pageParam }) =>
            itemsApi.itemActivities({ ...itemAt(url), before: pageParam || undefined }, { signal }),
        initialPageParam: 0,
        getNextPageParam: (last) => last.next || undefined,
    })

/** One change of the description that the log names, with its text before and after. */
export const descriptionChangeOptions = (url: string, entry: number) =>
    queryOptions({
        queryKey: [...itemKeys.detail(url), "activities", "description", entry] as const,
        queryFn: ({ signal }) =>
            itemsApi.descriptionChange({ ...itemAt(url), entry: String(entry) }, { signal }),
    })

export const reactOptions = (url: string) =>
    mutationOptions({
        mutationFn: ({ comment, body }: { comment: number; body: ReactInput }) =>
            itemsApi.react({ ...itemAt(url), comment: String(comment), body }),
    })

/** The versions of the description, or of one comment, newest first. */
export const textVersionsOptions = (url: string, comment?: number) =>
    queryOptions({
        queryKey: [...itemKeys.detail(url), "versions", comment ?? 0] as const,
        queryFn: async ({ signal }) =>
            (await itemsApi.textVersions({ ...itemAt(url), comment }, { signal })).versions,
    })

/** Brings a deleted comment back. */
export const restoreCommentOptions = (url: string) =>
    mutationOptions({
        mutationFn: (comment: number) =>
            itemsApi.restoreComment({ ...itemAt(url), comment: String(comment) }),
    })

/** Deletes a deleted comment for good. */
export const purgeCommentOptions = (url: string) =>
    mutationOptions({
        mutationFn: (comment: number) =>
            itemsApi.purgeComment({ ...itemAt(url), comment: String(comment) }),
    })
