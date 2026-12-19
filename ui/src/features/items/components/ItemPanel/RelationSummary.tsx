import { Button } from "@kam/ui"
import { propertyParts } from "./styles"
import { ArrowUpRight, ChevronDown, ChevronRight, Network, Pencil, Plus } from "@kam/ui/icons"
import { Fragment, useState } from "react"
import type { RelatedItem } from "../../boardDisplay"
import { useItemPanelLinks } from "../../hooks/useItemPanelRelations"
import { RelationIcon, type RelationLabel } from "../../RelationIcon"
import { usePanel } from "./context"
import { LinkedItem, LockedLink } from "./LinkedItem"
import { relationLabel, type Relation } from "./relationKinds"

// The row of the relations: its name as a button, the chips, and the buttons to add and manage. Its own rules win
// over the buttons' looks.
const summary =
    "flex min-h-6.75 items-start gap-1.25 text-xs text-muted-foreground [&_button]:flex [&_button]:items-center [&_button]:gap-1.25 [&_button:hover]:bg-muted [&_svg]:size-3.5 [&_svg]:flex-none *:data-[size=icon-sm]:py-1.25 max-[621px]:*:data-[size=icon-sm]:min-w-6.5 [&>button:first-child]:w-29.25 [&>button:first-child]:flex-none [&>button:first-child]:rounded-lg [&>button:first-child]:py-1 max-[621px]:[&>button:first-child]:w-24.75 max-[621px]:[&>button:first-child]:text-[11px] [&>div]:flex [&>div]:min-w-0 [&>div]:flex-wrap [&>div]:items-center [&>div]:gap-1.25 [&>div]:pt-0.5 " +
    "[&_.preview-link.compact]:gap-1 [&_.preview-link.compact]:rounded-[5px] [&_.preview-link.compact]:border [&_.preview-link.compact]:border-line [&_.preview-link.compact]:bg-muted [&_.preview-link.compact]:px-1.5 [&_.preview-link.compact]:py-0.5 [&_.preview-link.compact]:text-[11px] [&_.preview-link.compact]:text-foreground max-[621px]:[&_.preview-link.compact]:px-0.75 max-[621px]:[&_.preview-link.compact]:py-px [&_.preview-link.compact:hover]:border-(--link) [&_.preview-link.compact_span]:text-[11px] [&_.preview-link.compact_span]:text-inherit"

/** The relations in the overview: chips in the compact view, one row each in the full view. */
export function RelationSummary({ compact }: { compact: boolean }) {
    const { canEdit, restrictedRefs, relationEditor } = usePanel()
    const { linkedRows, parent, children, relations } = useItemPanelLinks()
    const [open, setOpen] = useState(false)
    const count = (parent ? 1 : 0) + restrictedRefs.length + children.length + relations.length
    if (!count && !canEdit) return null
    const related = relations.flatMap((relation) => {
        const target = linkedRows.find((row) => row.id === relation.otherId)
        return target ? [{ relation, target }] : []
    })
    return (
        <div className="mt-1.5">
            <div className={summary}>
                <button
                    aria-expanded={!compact || open}
                    onClick={() =>
                        compact ? setOpen(!open) : relationEditor.manage("relation-parent")
                    }
                >
                    <Network />
                    Relations
                    {compact && (open ? <ChevronDown /> : <ChevronRight />)}
                </button>
                {compact && !open && (
                    <div>
                        {restrictedRefs.map((r) => (
                            <LockedLink key={r.direction + r.displayKey} entry={r} compact />
                        ))}
                        {parent && <LinkedItem row={parent} label="Parent" compact chip />}
                        {children.map((child) => (
                            <LinkedItem key={child.id} row={child} label="Sub-item" compact chip />
                        ))}
                        {related.map(({ relation, target }) => (
                            <LinkedItem
                                key={relation.id}
                                row={target}
                                label={relationLabel(relation)}
                                compact
                                chip
                            />
                        ))}
                    </div>
                )}
                {canEdit && (
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label="Add relation"
                        title="Add relation"
                        onClick={() => relationEditor.manage("relation-kind", "new")}
                    >
                        <Plus />
                    </Button>
                )}
                <Button
                    variant="ghost"
                    size="icon-sm"
                    title="Manage relations"
                    aria-label="Manage relations"
                    onClick={() => relationEditor.manage("relation-parent")}
                >
                    <ArrowUpRight />
                </Button>
            </div>
            {(!compact || open) && (
                <div
                    className={
                        "grid auto-rows-[minmax(27px,auto)] grid-cols-[110px_minmax(0,1fr)] items-center gap-y-1 [&>span]:flex [&>span]:min-h-6.75 [&>span]:self-start " +
                        propertyParts
                    }
                >
                    {" "}
                    {restrictedRefs.map((r) => (
                        <Fragment key={r.direction + r.displayKey}>
                            <span>
                                <RelationIcon label={r.direction} />
                                {r.direction}
                            </span>
                            <div>
                                <LockedLink entry={r} />
                            </div>
                        </Fragment>
                    ))}
                    {parent && <RelationRow label="Parent" row={parent} target="relation-parent" />}
                    {children.map((child) => (
                        <RelationRow
                            key={child.id}
                            label="Sub-item"
                            row={child}
                            target={"child-" + child.id}
                        />
                    ))}
                    {related.map(({ relation, target }) => (
                        <RelationRow
                            key={relation.id}
                            label={relationLabel(relation)}
                            row={target}
                            target={"relation-" + relation.id}
                            relation={relation}
                        />
                    ))}
                </div>
            )}
        </div>
    )
}

/** One relation in the full view, with a button to change it in the Relations tab, or to look at it there. */
function RelationRow({
    label,
    row,
    target,
    relation,
}: {
    label: RelationLabel
    row: RelatedItem
    target: string
    relation?: Relation
}) {
    const { canEdit, projectKey, relationEditor } = usePanel()
    const changes = canEdit && row.writable !== false && !relation?.directed
    const action =
        (changes ? "Manage " : "View ") +
        label +
        " " +
        (row.projectKey ?? projectKey) +
        "-" +
        row.number
    return (
        <>
            <span className="text-xs">
                <RelationIcon label={label} />
                <span className="truncate" title={label}>
                    {label}
                </span>
            </span>
            <div className="flex min-w-0 items-center gap-1">
                <LinkedItem row={row} label={label} compact />
                <Button
                    variant="ghost"
                    size="icon-sm"
                    className="shrink-0 text-muted"
                    aria-label={action}
                    title={action}
                    onClick={() =>
                        canEdit && relation?.canEditOther && !relation.directed
                            ? relationEditor.manage("relation-kind", relation.id)
                            : relationEditor.manage(target)
                    }
                >
                    {changes ? <Pencil size={13} /> : <Network size={13} />}
                </Button>
            </div>
        </>
    )
}
