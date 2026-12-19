import { FileText, Globe, TriangleAlert } from "@kam/ui/icons"
import { useQuery } from "@tanstack/react-query"
import type { ReactNode } from "react"
import { previewLinkOptions } from "../../../../shared/api/hooks/items"
import { boardPreviewOptions } from "../../../../shared/api/hooks/projects"
import { wikiPageOptions } from "../../../../shared/api/hooks/wiki"
import { LoadingRows } from "../../../../shared/components/Loading"
import {
    CodeSubjectCard,
    mayBeCodeSubject,
    useCodeSubject,
} from "../../../../shared/editor/CodePreview"
import { referenceState, type Item, type Label, type Person, type State } from "../../boardDisplay"
import { ItemPreview } from "../../PlanningPreview"
import { warnings, type Target } from "./target"
import { cn } from "@kam/ui"
import { productName } from "../../../../shared/lib/product"

type Board = { items: Item[]; states: State[]; labels: Label[]; people: Person[] }

const site = cn("flex items-center gap-1.5 text-muted [&_svg]:shrink-0")
const clamped = cn("line-clamp-4 text-muted")

function Note({ children }: { children: ReactNode }) {
    return <p className="text-muted">{children}</p>
}

/** The card of what a link points to. */
export function TargetCard({ target }: { target: Target }) {
    if (target.kind === "item") return <ItemCard target={target} />
    if (target.kind === "wiki") return <WikiCard target={target} />
    if (mayBeCodeSubject(target.url)) return <CodeCard target={target} />
    return <WebCard target={target} />
}

function ItemCard({ target }: { target: Extract<Target, { kind: "item" }> }) {
    const board = useQuery({
        // The board brings the item along even when it is older closed work (ATL-223).
        ...boardPreviewOptions(
            decodeURIComponent(target.workspace),
            decodeURIComponent(target.project),
            target.item,
        ),
        select: (answer): Board => answer,
        staleTime: 60000,
    })
    if (board.isPending) return <LoadingRows label="Loading preview" rows={3} />
    const key = (item: Item) => decodeURIComponent(target.project) + "-" + item.number
    const item = board.data?.items.find(
        (row) => row.id === target.item || key(row).toUpperCase() === target.item.toUpperCase(),
    )
    if (!board.data || !item) return <Note>This work item isn’t available to you.</Note>
    return (
        <ItemPreview
            item={item}
            itemKey={key(item)}
            state={referenceState(item, board.data.states)}
            labels={board.data.labels}
            people={board.data.people}
        />
    )
}

function WikiCard({ target }: { target: Extract<Target, { kind: "wiki" }> }) {
    const page = useQuery({ ...wikiPageOptions(target.page), staleTime: 60000 })
    if (page.isPending) return <LoadingRows label="Loading preview" rows={3} />
    if (!page.data) return <Note>This page isn’t available to you.</Note>
    const start = page.data.body
        .replace(/^---\r?\n[\s\S]*?\n---\r?\n/, "")
        .replace(/!?\[([^\]]*)\]\([^)]*\)/g, "$1")
        .replace(/^[\s>]*(?:#+|[-*+]|\d+\.)\s+|[*_`~|]/gm, "")
        .trim()
    return (
        <>
            <div className={site}>
                <FileText size={14} /> Wiki page
            </div>
            <strong>{page.data.title}</strong>
            {start && <p className={clamped}>{start.slice(0, 400)}</p>}
        </>
    )
}

function WebCard({ target }: { target: Extract<Target, { kind: "web" }> }) {
    const { url, workspace } = target
    const preview = useQuery({
        ...previewLinkOptions(workspace ?? "", url.href),
        enabled: !!workspace,
        staleTime: 600000,
    })
    const page = preview.data?.page
    return (
        <>
            {page?.image && (
                <img
                    className="-mx-3.5 -mt-3 mb-1 max-h-42 w-[calc(100%+28px)] max-w-none rounded-t-[9px] bg-white object-cover"
                    src={page.image}
                    alt=""
                />
            )}
            <div className={site}>
                <Globe size={14} /> <b className="font-medium text-foreground">{url.hostname}</b>
                {page?.site && page.site.toLowerCase() !== url.hostname && <span>{page.site}</span>}
            </div>
            {page && <strong>{page.title}</strong>}
            {page?.description && <p className={clamped}>{page.description}</p>}
            {preview.isLoading && <LoadingRows label="Loading preview" rows={3} />}
            {preview.data?.opened === false && (
                <Note>
                    No preview. {productName} only opens public sites, and skips links that may
                    contain access codes.
                </Note>
            )}
            {(preview.isError || (preview.data?.opened && !page)) && (
                <Note>No preview is available for this page.</Note>
            )}
            {warnings(url, target.text).map((text) => (
                <p key={text} className="flex gap-1.5 text-amber-700 dark:text-amber-400">
                    <TriangleAlert size={14} className="shrink-0" /> {text}
                </p>
            ))}
            <small className="truncate text-muted">
                {url.host + url.pathname + (url.search && "?…")}
            </small>
        </>
    )
}

// An issue or a pull request at a code host the person can read there shows as one (ATL-227). Anything else, or what
// the person may not see, shows as any other page.
function CodeCard({ target }: { target: Extract<Target, { kind: "web" }> }) {
    const subject = useCodeSubject(target.url)
    if (subject.loading) return <LoadingRows label="Loading preview" rows={3} />
    if (subject.answer) return <CodeSubjectCard answer={subject.answer} />
    if (target.unchecked) return <Note>No preview is available for this link.</Note>
    return <WebCard target={target} />
}
