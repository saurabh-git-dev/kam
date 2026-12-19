import { Button } from "@kam/ui"
import { BookOpen, FileText, Lock, UserRound } from "@kam/ui/icons"
import { useState } from "react"
import { LoadingRows } from "../../../../shared/components/Loading"
import { NarrowMenuButton } from "../../../../shared/components/NarrowMenuButton"
import { useWiki } from "../../hooks/useWiki"
import { useWikiTree } from "../../hooks/useWikiTree"
import { useWikiWriting } from "../../hooks/useWikiWriting"
import { PageFiles } from "./PageFiles"
import { PageList } from "./PageList"
import { PagePath, trailTo } from "./PagePath"
import { PageView } from "./PageView"
import { Writing } from "./Writing"

/** The workspace's wiki: the pages in a tree beside the open one, which is read, written or made here. */
export function Wiki({ workspace }: { workspace: string }) {
    const wiki = useWiki(workspace)
    const tree = useWikiTree(wiki)
    const writing = useWikiWriting(wiki)
    // On a narrow screen the list of pages opens from a button.
    const [listed, setListed] = useState(false)
    const { index, id, page } = wiki
    if (index.isError) return <p role="alert">Could not load workspace pages.</p>
    if (!index.data) return <LoadingRows label="Loading pages" rows={6} className="p-6" />
    const draft = writing.writing?.start
    const current = page.data
    const start = (parentId?: string, personal = false) => {
        setListed(false)
        writing.start(parentId, personal)
    }
    const showFiles =
        !!current &&
        (!writing.writing || !!draft?.id) &&
        index.data.filesEnabled &&
        !!(index.data.canEdit || wiki.files.data?.length)
    return (
        <div className="flex min-h-0 flex-1 flex-col overflow-auto md:flex-row">
            <div className="px-4 pt-4 md:hidden">
                <NarrowMenuButton
                    label="Wiki pages"
                    open={listed}
                    controls="wiki-pages"
                    toggle={() => setListed(!listed)}
                >
                    <FileText size={16} />
                    Pages
                </NarrowMenuButton>
            </div>
            {/* A link chosen in the list closes it on a narrow screen. */}
            {/* oxlint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-noninteractive-element-interactions -- a link chosen inside closes the list; Enter on a link clicks it too */}
            <aside
                id="wiki-pages"
                onClick={(event) => (event.target as HTMLElement).closest("a") && setListed(false)}
                className={
                    (listed ? "" : "max-md:hidden ") +
                    "shrink-0 overflow-auto border-r bg-sidebar p-3 max-md:mx-4 max-md:mt-2 max-md:max-h-[60dvh] max-md:rounded-md max-md:border md:w-72"
                }
            >
                <PageList
                    wiki={wiki}
                    tree={tree}
                    current={!draft || draft.id ? id : undefined}
                    start={start}
                />
            </aside>
            <div className="min-w-0 flex-1 md:overflow-auto" key={id}>
                <div className="mx-auto max-w-3xl">
                    <article className="min-w-0 p-6 sm:p-10">
                        <PagePath
                            trail={trailTo(draft ? (draft.id ?? draft.parentId) : id, wiki.byId)}
                            adding={!!draft && !draft.id}
                        />
                        {!writing.writing && !writing.kept && current && (
                            <div className="mb-6 flex items-center gap-2 text-xs text-muted">
                                {current.private ? <Lock size={14} /> : <UserRound size={14} />}
                                {current.private
                                    ? "Only you can see this page"
                                    : "Visible to everyone in this workspace"}
                            </div>
                        )}
                        <Shown wiki={wiki} tree={tree} writing={writing} start={start} />
                    </article>
                    {showFiles && <PageFiles wiki={wiki} />}
                </div>
            </div>
        </div>
    )
}

/** What the page area shows: the editor, a first page to make, the page, or why it can't. */
function Shown({
    wiki,
    tree,
    writing,
    start,
}: {
    wiki: ReturnType<typeof useWiki>
    tree: ReturnType<typeof useWikiTree>
    writing: ReturnType<typeof useWikiWriting>
    start: () => void
}) {
    const { id, page, index } = wiki
    if (writing.writing) return <Writing wiki={wiki} writing={writing} />
    if (!id)
        return (
            <div className="flex flex-col items-center gap-4 p-12 text-[17px]">
                <BookOpen />
                <h2>Start your workspace Wiki</h2>
                {index.data?.canEdit && <Button onClick={() => start()}>Create first page</Button>}
            </div>
        )
    if (page.error) return <p role="alert">{page.error.message}</p>
    if (!page.data) return <LoadingRows label="Loading page" rows={6} />
    return <PageView current={page.data} wiki={wiki} tree={tree} writing={writing} />
}
