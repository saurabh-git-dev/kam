import { Button, cn } from "@kam/ui"
import { ChevronRight, FileText, Plus } from "@kam/ui/icons"
import { AppLink } from "../../../../shared/components/AppLink"
import type { WikiState } from "../../hooks/useWiki"
import { dragged, type WikiTree } from "../../hooks/useWikiTree"

const link = cn(
    "flex min-w-20 flex-1 items-center justify-start gap-2.25 rounded-[7px] px-1 py-2 text-[13px] font-medium text-muted hover:bg-soft aria-[current]:bg-primary/12 aria-[current]:text-(--link)",
)

/** The pages under one page, or at the top of the shared or private pages, each with its own below it. */
export function PageTree({
    parent,
    personal,
    wiki,
    tree,
    current,
    start,
}: {
    parent: string | null
    personal: boolean
    wiki: WikiState
    tree: WikiTree
    /** The page that is open, unless a new one is being written. */
    current?: string
    start: (parentId: string, personal: boolean) => void
}) {
    const canEdit = wiki.index.data?.canEdit
    return (tree.children.get(parent) ?? [])
        .filter((p) => p.private === personal)
        .map((p) => {
            const expanded = tree.isOpen(p.id)
            const nested = tree.children.has(p.id)
            return (
                <div key={p.id}>
                    <div
                        className="group flex items-center gap-0.5 rounded-md data-over:bg-primary/14 data-over:outline data-over:-outline-offset-1 data-over:outline-primary data-over:outline-dashed"
                        draggable={canEdit}
                        onDragStart={(event) => {
                            // The browser would drag the address of the link.
                            event.dataTransfer.clearData()
                            event.dataTransfer.setData(dragged, p.id)
                            event.dataTransfer.effectAllowed = "move"
                        }}
                        onDragEnd={tree.dragEnd}
                        {...tree.target(p.id, { parentId: p.id, private: p.private })}
                    >
                        {nested ? (
                            <Button
                                variant="ghost"
                                size="icon-sm"
                                aria-expanded={expanded}
                                aria-label={(expanded ? "Collapse " : "Expand ") + p.title}
                                onClick={() => tree.toggle(p.id)}
                            >
                                <ChevronRight size={14} className={expanded ? "rotate-90" : ""} />
                            </Button>
                        ) : (
                            <span className="w-7 shrink-0" />
                        )}
                        <AppLink
                            className={link}
                            title={p.title}
                            href={"?page=" + p.id}
                            aria-current={current === p.id ? "page" : undefined}
                        >
                            <FileText size={14} className="shrink-0" />
                            <span className="truncate">{p.title}</span>
                        </AppLink>
                        {canEdit && (
                            <Button
                                variant="ghost"
                                size="icon-sm"
                                // Shown on hover and keyboard focus, so the tree is not a column of plus signs. Touch screens always show it.
                                className="pointer-fine:opacity-0 pointer-fine:group-focus-within:opacity-100 pointer-fine:group-hover:opacity-100"
                                title={"Add child page under " + p.title}
                                aria-label={"Add child page under " + p.title}
                                onClick={() => {
                                    if (!expanded) tree.toggle(p.id)
                                    start(p.id, p.private)
                                }}
                            >
                                <Plus size={14} />
                            </Button>
                        )}
                    </div>
                    {expanded && nested && (
                        <div className="ml-3 border-l border-line pl-1">
                            <PageTree
                                parent={p.id}
                                personal={personal}
                                wiki={wiki}
                                tree={tree}
                                current={current}
                                start={start}
                            />
                        </div>
                    )}
                </div>
            )
        })
}
