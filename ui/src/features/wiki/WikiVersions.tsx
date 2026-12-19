import type { WikiVersionRow } from "@kam/api"
import { fullText } from "../../shared/lib/dates"
import { useState } from "react"
import { useMutation, useQuery } from "@tanstack/react-query"
import { Button, Dialog, DialogContent, DialogDescription, DialogTitle } from "@kam/ui"
import { LoadingRows } from "../../shared/components/Loading"
import { Markdown } from "../../shared/editor/Markdown"
import type { WikiPage } from "./types"
import { TextChanges } from "./TextChanges"
import { confirm } from "../../shared/lib/confirm"
import { statusOf } from "./statusOf"
import {
    wikiApi,
    wikiPageAt,
    wikiVersionOptions,
    wikiVersionsOptions,
} from "../../shared/api/hooks/wiki"

type VersionText = WikiVersionRow

/** One earlier text of the page at this address. */
export async function loadVersion(page: string, revision: number): Promise<VersionText> {
    return wikiApi.wikiVersion({ page: wikiPageAt(page), revision: String(revision) }).catch(() => {
        throw new Error("This version is not available.")
    })
}

/** The earlier texts of a page: what changed in each, and a way back. */
export function WikiVersions({
    url,
    page,
    canEdit,
    close,
    restored,
}: {
    /** The address of the page. */
    url: string
    page: WikiPage
    canEdit: boolean
    close: () => void
    restored: () => Promise<void>
}) {
    const versions = useQuery(wikiVersionsOptions(url, page.revision))
    const [chosen, choose] = useState(page.revision)
    const [show, setShow] = useState<"changes" | "now" | "text">("changes")
    const list = versions.data ?? []
    const before = list[list.findIndex((one) => one.revision === chosen) + 1]?.revision
    const text = useQuery({ ...wikiVersionOptions(url, chosen), staleTime: Infinity })
    const earlier = useQuery({
        ...wikiVersionOptions(url, before!),
        enabled: before !== undefined,
        staleTime: Infinity,
    })
    const restore = useMutation({
        mutationFn: async (version: VersionText) => {
            const body = { title: version.title, body: version.body, revision: page.revision }
            const status = await wikiApi
                .updateWikiPage({ page: wikiPageAt(url), body })
                .then(() => 200, statusOf)
            if (status === 409)
                throw new Error(
                    "Someone published this page meanwhile. Close this window and look at it first.",
                )
            if (status !== 200)
                throw new Error("Could not restore this version. Check your access.")
        },
        onSuccess: restored,
    })
    const current = text.data
    const first = before === undefined
    const ready = current && (first || earlier.data)
    const views = [
        ["changes", first ? "First version" : "What changed"],
        ["now", "Compared with now"],
        ["text", "Full text"],
    ] as const
    return (
        <Dialog open onOpenChange={(open) => !open && close()}>
            <DialogContent className="flex h-[85dvh] flex-col gap-3 p-5 sm:max-w-5xl">
                <DialogTitle>Versions of “{page.title}”</DialogTitle>
                <DialogDescription className="sr-only">
                    Choose a version to see what changed in it, or to restore it.
                </DialogDescription>
                <div className="flex min-h-0 flex-1 flex-col gap-4 md:flex-row">
                    <nav
                        aria-label="Versions"
                        className="max-h-40 shrink-0 overflow-auto md:max-h-none md:w-60"
                    >
                        {versions.error && <p role="alert">{versions.error.message}</p>}
                        {versions.isPending && <LoadingRows label="Loading versions" rows={4} />}
                        <ul className="grid gap-1">
                            {list.map((one) => (
                                <li key={one.revision}>
                                    <button
                                        type="button"
                                        className={
                                            "w-full rounded-md px-3 py-2 text-left hover:bg-sidebar " +
                                            (one.revision === chosen
                                                ? "bg-sidebar ring-1 ring-primary"
                                                : "")
                                        }
                                        aria-current={one.revision === chosen || undefined}
                                        onClick={() => choose(one.revision)}
                                    >
                                        <span className="block text-sm font-medium">
                                            {fullText(one.editedAt)}
                                        </span>
                                        <span className="block truncate text-xs text-muted">
                                            {one.editor}
                                            {one.revision === page.revision && " · published now"}
                                        </span>
                                    </button>
                                </li>
                            ))}
                        </ul>
                    </nav>
                    <div className="flex min-h-0 min-w-0 flex-1 flex-col gap-3">
                        <div className="flex flex-wrap items-center gap-2">
                            <div role="group" aria-label="Show" className="flex flex-wrap gap-1">
                                {views.map(([key, label]) => (
                                    <Button
                                        key={key}
                                        type="button"
                                        size="sm"
                                        variant={show === key ? "default" : "outline"}
                                        aria-pressed={show === key}
                                        onClick={() => setShow(key)}
                                    >
                                        {label}
                                    </Button>
                                ))}
                            </div>
                            {canEdit && chosen !== page.revision && (
                                <Button
                                    type="button"
                                    variant="outline"
                                    size="sm"
                                    className="ml-auto"
                                    disabled={!current || restore.isPending}
                                    onClick={() =>
                                        confirm(
                                            {
                                                title: "Publish this version again?",
                                                about: "The text of now stays in the list, so you can go back.",
                                                action: "Publish",
                                            },
                                            () => restore.mutate(current!),
                                        )
                                    }
                                >
                                    Restore this version
                                </Button>
                            )}
                        </div>
                        {restore.error && <p role="alert">{restore.error.message}</p>}
                        <div
                            className="min-h-0 flex-1 overflow-auto"
                            tabIndex={0}
                            aria-label="Version"
                            role="region"
                        >
                            <Shown
                                error={text.error ?? earlier.error}
                                ready={!!ready}
                                show={show}
                                current={current!}
                                earlier={earlier.data}
                                page={page}
                            />
                        </div>
                    </div>
                </div>
            </DialogContent>
        </Dialog>
    )
}

/** The chosen version: what changed in it, how it differs from now, or its whole text. */
function Shown({
    error,
    ready,
    show,
    current,
    earlier,
    page,
}: {
    error: Error | null
    ready: boolean
    show: "changes" | "now" | "text"
    current: VersionText
    earlier?: VersionText
    page: WikiPage
}) {
    if (error) return <p role="alert">{error.message}</p>
    if (!ready) return <LoadingRows label="Loading version" rows={6} />
    if (show === "text")
        return (
            <>
                <h2 className="mb-4 text-2xl font-semibold">{current.title}</h2>
                <Markdown text={current.body} />
            </>
        )
    if (show === "now") return <Compared from={current} to={page} />
    return <Compared from={earlier ?? { title: "", body: "" }} to={current} />
}

function Compared({ from, to }: Record<"from" | "to", { title: string; body: string }>) {
    return (
        <>
            {from.title !== to.title && from.title && (
                <p className="mb-3 text-sm">
                    Title: <del className="text-muted">{from.title}</del> →{" "}
                    <strong>{to.title}</strong>
                </p>
            )}
            <TextChanges from={from.body} to={to.body} />
        </>
    )
}
