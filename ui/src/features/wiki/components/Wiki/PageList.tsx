import { Button } from "@kam/ui"
import { Lock, Plus, UserRound } from "@kam/ui/icons"
import { ErrorText } from "../../../../shared/components/ErrorText"
import type { WikiState } from "../../hooks/useWiki"
import type { WikiTree } from "../../hooks/useWikiTree"
import { DeletedPages } from "./DeletedPages"
import { PageTree } from "./PageTree"

/** The shared pages and the person's private ones, each a tree to drop pages on, and the deleted pages. */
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
    return (
        <>
            {[false, true].map((personal) => {
                const name = personal ? "Private" : "Workspace pages"
                const none = !pages.some((p) => p.private)
                if (personal && !canEdit && none) return null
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
                        {personal && none && (
                            <p className="px-2 text-xs text-muted">Only you can see pages here.</p>
                        )}
                    </section>
                )
            })}
            <ErrorText error={wiki.move.error} className="mt-2 px-2 text-xs" />
            <DeletedPages wiki={wiki} />
        </>
    )
}
