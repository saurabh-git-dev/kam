import { Button, SearchInput } from "@kam/ui"
import { Lock, Plus, UserRound } from "@kam/ui/icons"
import { ErrorText } from "../../../../shared/components/ErrorText"
import type { WikiState } from "../../hooks/useWiki"
import type { WikiTree } from "../../hooks/useWikiTree"
import { DeletedPages } from "./DeletedPages"
import { PageTree } from "./PageTree"

export function PageList({
    wiki,
    tree,
    current,
    start,
}: {
    wiki: WikiState
    tree: WikiTree
    current?: string
    start: (parentId: string | undefined, personal: boolean) => void
}) {
    const { pages } = wiki
    const canEdit = !!wiki.index.data?.canEdit
    const filtering = !!tree.filter.trim()
    return (
        <>
            <SearchInput
                className="mb-3"
                aria-label="Filter pages by title"
                placeholder="Filter pages"
                value={tree.filter}
                onChange={(event) => tree.setFilter(event.target.value)}
            />
            {tree.empty && (
                <p role="status" className="px-2 pb-3 text-ink-faint">
                    No page title matches “{tree.filter.trim()}”.
                </p>
            )}
            {[false, true].map((personal) => {
                const name = personal ? "Private" : "Workspace pages"
                const none = !pages.some((p) => p.private)
                if (personal && !canEdit && none) return null
                if (filtering && !tree.children.get(null)?.some((p) => p.private === personal))
                    return null
                return (
                    <section
                        key={name}
                        aria-label={name}
                        className="rounded-md pb-3 not-first:border-t not-first:border-line not-first:pt-3 data-over:bg-primary/14 data-over:outline data-over:-outline-offset-1 data-over:outline-primary data-over:outline-dashed"
                        {...tree.target(name, { private: personal })}
                    >
                        <div className="mb-3 flex items-center justify-between px-2 font-semibold">
                            <span className="flex items-center gap-1.5">
                                {personal ? (
                                    <Lock size={13} aria-hidden />
                                ) : (
                                    <UserRound size={13} aria-hidden />
                                )}
                                {name}
                            </span>
                            {canEdit && (
                                <Button
                                    variant="ghost"
                                    size="icon-sm"
                                    aria-label={personal ? "New private page" : "New page"}
                                    title={personal ? "New private page" : "New page"}
                                    onClick={() => start(undefined, personal)}
                                >
                                    <Plus size={16} />
                                </Button>
                            )}
                        </div>
                        <PageTree
                            parent={null}
                            personal={personal}
                            wiki={wiki}
                            tree={tree}
                            current={current}
                            start={start}
                        />
                        {personal && none && !filtering && (
                            <p className="px-2 text-xs text-ink-faint">
                                Only you can see pages here.
                            </p>
                        )}
                    </section>
                )
            })}
            <ErrorText error={wiki.move.error} className="mt-2 px-2 text-xs" />
            <DeletedPages wiki={wiki} />
        </>
    )
}
