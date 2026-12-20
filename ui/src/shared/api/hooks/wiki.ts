// The wiki, on the generated client (ATL-225).
import { WikiApi, type MoveWikiPageInput } from "@kam/api"
import { mutationOptions, queryOptions } from "@tanstack/react-query"
import { configuration } from "../client"

export const wikiApi = /* @__PURE__ */ new WikiApi(configuration)

const base = "/api/v1/wiki"

/** The page of an address such as /api/v1/wiki/<page>, which the wiki's pages use to name a page in keys. */
export const wikiPageAt = (url: string) => decodeURIComponent(url.slice(url.lastIndexOf("/") + 1))

export const wikiKeys = {
    all: [base] as const,
    page: (page: string | undefined) => [base, page] as const,
    files: (page: string | undefined) => [base, page, "files"] as const,
    versions: (url: string, revision: number) => [url, "versions", revision] as const,
    version: (url: string, revision: number | undefined) => [url, "version", revision] as const,
    /** The texts a draft from `from` is put together with, when `to` is published. */
    merge: (url: string, from: number, to: number) => [url, "merge", from, to] as const,
}

// A page says whether it is private as "private", which the generated models call "_private". The wiki's pages read
// what kam sent, so these keep its own names.

/** Every page the person can open, and the deleted ones. */
export const wikiIndexOptions = () =>
    queryOptions({
        queryKey: wikiKeys.all,
        queryFn: ({ signal }) => wikiApi.wikiIndex({ signal }),
    })

export const wikiPageOptions = (page: string) =>
    queryOptions({
        queryKey: wikiKeys.page(page),
        queryFn: ({ signal }) => wikiApi.wikiPage({ page }, { signal }),
    })

/** The files of a page. */
export const listWikiFilesOptions = (page: string) =>
    queryOptions({
        queryKey: wikiKeys.files(page),
        queryFn: async ({ signal }) => (await wikiApi.listWikiFiles({ page }, { signal })).items,
    })

/** The earlier texts of the page at this address, newest first; revision is the one shown now. */
export const wikiVersionsOptions = (url: string, revision: number) =>
    queryOptions({
        queryKey: wikiKeys.versions(url, revision),
        queryFn: async ({ signal }) =>
            (await wikiApi.wikiVersions({ page: wikiPageAt(url) }, { signal })).items,
    })

/** One earlier text of the page at this address. */
export const wikiVersionOptions = (url: string, revision: number) =>
    queryOptions({
        queryKey: wikiKeys.version(url, revision),
        queryFn: ({ signal }) =>
            wikiApi.wikiVersion({ page: wikiPageAt(url), revision: String(revision) }, { signal }),
    })

export const moveWikiPageOptions = () =>
    mutationOptions({
        mutationFn: ({ page, body }: { page: string; body: MoveWikiPageInput }) =>
            wikiApi.moveWikiPage({ page, body }),
    })

/** What saving a text at an item or a wiki page would do with each file it shows. It changes nothing (ATL-296). */
export const checkTextFiles = (body: string, at: { item?: string; page?: string }) =>
    wikiApi.checkTextFiles({ body: { body, ...at } })
