import { Button } from "@kam/ui"
import { option } from "../Pickers/styles"
import { Pencil, Plus, X } from "@kam/ui/icons"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { useItemPanelLinks, useRelationSearch } from "../../hooks/useItemPanelLinks"
import { usePanel } from "./context"
import { LinkedItem, LockedLink } from "./LinkedItem"
import { RelationForm } from "./RelationForm"
import { relationConflict, relationLabel, type Relation } from "./relationKinds"

const heading = "px-2 pt-1.5 pb-0.5 text-sm font-medium text-ink-faint"
const hidden =
    "opacity-0 group-hover/row:opacity-100 focus-visible:opacity-100 pointer-coarse:opacity-100"

/** The item's relations under the name of their kind, such as Blocks or Relates to, then adding one. */
export function RelatedItems() {
    const { canEdit, relationEditor } = usePanel()
    const search = useRelationSearch(canEdit)
    const { relations, restrictedBlocks } = useItemPanelLinks()
    const kinds = [
        ...new Set([...relations.map(relationLabel), ...restrictedBlocks.map((r) => r.direction)]),
    ]
    return (
        <div role="group" aria-label="Relationships">
            {search.failed && <p role="alert">Could not load other projects.</p>}
            {kinds.map((kind) => (
                <div key={kind}>
                    <h4 className={heading}>{kind}</h4>
                    <ul>
                        {restrictedBlocks
                            .filter((r) => r.direction === kind)
                            .map((r) => (
                                <li key={r.direction + r.displayKey} className="px-2 py-1">
                                    <LockedLink entry={r} />
                                </li>
                            ))}
                        {relations
                            .filter((relation) => relationLabel(relation) === kind)
                            .map((relation) => (
                                <RelationRow key={relation.id} relation={relation} />
                            ))}
                    </ul>
                </div>
            ))}
            {!kinds.length && !canEdit && (
                <p className="px-2 text-sm text-ink-faint">No relations</p>
            )}
            {canEdit && search.choices.length > 0 && (
                <div className="mt-1">
                    {relationEditor.editing === null ? (
                        <Button
                            variant="ghost"
                            size="xs"
                            onClick={() => relationEditor.manage("relation-kind", "new")}
                        >
                            <Plus size={14} /> Add relation
                        </Button>
                    ) : (
                        <RelationForm key={relationEditor.editing} search={search} />
                    )}
                </div>
            )}
        </div>
    )
}

function RelationRow({ relation }: { relation: Relation }) {
    const { canEdit, openItem, write, at, relationEditor } = usePanel()
    const { linkedRows } = useItemPanelLinks()
    const target = linkedRows.find((row) => row.id === relation.otherId)
    const label = relationLabel(relation)
    const other = relation.otherKey + "-" + relation.number
    return (
        <li
            id={"relation-" + relation.id}
            tabIndex={-1}
            className="group/row flex items-center gap-0.5"
        >
            {target ? (
                <LinkedItem row={target} label={label} />
            ) : (
                <button className={option} onClick={() => openItem(relation.otherId)}>
                    {other} {relation.title}
                </button>
            )}
            {relation.locked && (
                <small className="text-xs text-ink-faint">Reopen the duplicate to unlink</small>
            )}
            {canEdit && relation.canEditOther && !relation.directed && (
                <Button
                    variant="ghost"
                    size="icon-xs"
                    className={hidden}
                    aria-label={"Edit relationship with " + other}
                    title="Edit relationship"
                    onClick={() => relationEditor.manage("relation-kind", relation.id)}
                >
                    <Pencil />
                </Button>
            )}
            {canEdit && relation.canEditOther && !relation.locked && (
                <Button
                    variant="ghost"
                    size="icon-xs"
                    className={hidden}
                    title="Remove relationship"
                    aria-label={"Remove relationship with " + other}
                    disabled={write.isPending}
                    onClick={() =>
                        write.mutate(
                            {
                                run: () =>
                                    itemsApi.removeRelation({ ...at, relation: relation.id }),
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
                    <X />
                </Button>
            )}
        </li>
    )
}
