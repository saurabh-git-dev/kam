import { Button, cn } from "@kam/ui"
import { option } from "../Pickers/styles"
import { Network, Pencil, Plus, X } from "@kam/ui/icons"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { useItemPanelLinks, type RelationSearch } from "../../hooks/useItemPanelRelations"
import { RelationIcon } from "../../RelationIcon"
import { usePanel } from "./context"
import { LinkedItem, LockedLink } from "./LinkedItem"
import { RelationForm } from "./RelationForm"
import { relationConflict, relationLabel } from "./relationKinds"

const kindBox = cn(
    "inline-flex items-center gap-1 rounded-sm border border-line bg-muted px-1.5 py-0.5 text-xs text-muted",
)

/** Blocks, implements, relates to and duplicates, each in both directions, and the form to add or change one. */
export function RelatedItems({ search }: { search: RelationSearch }) {
    const { canEdit, openItem, write, at, relationEditor } = usePanel()
    const { linkedRows, relations, restrictedBlocks } = useItemPanelLinks()
    return (
        <section aria-label="Relationships" className="mb-5 border-t border-(--border) pt-3">
            <div className="mb-2 flex items-center gap-2 text-sm font-medium">
                <Network size={15} className="text-muted" />
                Related items
            </div>
            <ul className="grid gap-1.5">
                {restrictedBlocks.map((r) => (
                    <li
                        key={r.direction + r.displayKey}
                        className="flex flex-wrap items-center gap-2 rounded-md border border-line px-2 py-1.5"
                    >
                        <span className={kindBox}>
                            <RelationIcon label={r.direction} />
                            {r.direction}
                        </span>
                        <LockedLink entry={r} />
                    </li>
                ))}
                {relations.map((relation) => {
                    const target = linkedRows.find((row) => row.id === relation.otherId)
                    const label = relationLabel(relation)
                    const other = relation.otherKey + "-" + relation.number
                    return (
                        <li
                            key={relation.id}
                            id={"relation-" + relation.id}
                            tabIndex={-1}
                            className="flex flex-wrap items-center gap-1 rounded-md border border-line px-2 py-1.5"
                        >
                            <span className="flex min-w-0 flex-1 items-center gap-2">
                                <span className={kindBox}>
                                    <RelationIcon label={label} />
                                    {label}
                                </span>
                                {relation.locked && (
                                    <small className="text-xs text-muted">
                                        Reopen the duplicate to unlink
                                    </small>
                                )}
                            </span>
                            <div className="order-last min-w-0 basis-full">
                                {target ? (
                                    <LinkedItem row={target} label={label} />
                                ) : (
                                    <button
                                        className={option}
                                        onClick={() => openItem(relation.otherId)}
                                    >
                                        {relation.otherKey}-{relation.number} {relation.title}
                                    </button>
                                )}
                            </div>
                            {canEdit && relation.canEditOther && !relation.directed && (
                                <Button
                                    variant="ghost"
                                    size="icon-sm"
                                    className="text-muted"
                                    aria-label={"Edit relationship with " + other}
                                    title="Edit relationship"
                                    onClick={() =>
                                        relationEditor.manage("relation-kind", relation.id)
                                    }
                                >
                                    <Pencil size={14} />
                                </Button>
                            )}
                            {canEdit && relation.canEditOther && !relation.locked && (
                                <Button
                                    variant="ghost"
                                    size="icon-sm"
                                    className="text-muted hover:text-red-500"
                                    title="Remove relationship"
                                    aria-label={"Remove relationship with " + other}
                                    disabled={write.isPending}
                                    onClick={() =>
                                        write.mutate(
                                            {
                                                run: () =>
                                                    itemsApi.removeRelation({
                                                        ...at,
                                                        relation: relation.id,
                                                    }),
                                                wide: true,
                                                conflict: relationConflict,
                                            },
                                            {
                                                onSuccess: () => {
                                                    if (relationEditor.editing === relation.id)
                                                        relationEditor.setEditing(null)
                                                },
                                            },
                                        )
                                    }
                                >
                                    <X size={14} />
                                </Button>
                            )}
                        </li>
                    )
                })}
            </ul>
            {canEdit && search.choices.length > 0 && (
                <div className="mt-2">
                    {relationEditor.editing === null ? (
                        <Button
                            variant="outline"
                            size="sm"
                            onClick={() => relationEditor.manage("relation-kind", "new")}
                        >
                            <Plus size={14} /> Add relationship
                        </Button>
                    ) : (
                        <RelationForm key={relationEditor.editing} search={search} />
                    )}
                </div>
            )}
        </section>
    )
}
