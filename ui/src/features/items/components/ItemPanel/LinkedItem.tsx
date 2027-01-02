import { WorkflowIcon } from "@kam/ui/workflow"
import { referenceState, type RelatedItem } from "../../boardDisplay"
import { RestrictedLink, type RestrictedRef } from "../../CardDetails"
import { ItemPreview, PreviewLink } from "../../PlanningPreview"
import { RelationIcon, type RelationLabel } from "../../RelationIcon"
import { usePanel } from "./context"

export function LinkedItem({
    row,
    label,
    compact = false,
    chip = false,
}: {
    row: RelatedItem
    label: RelationLabel
    compact?: boolean
    chip?: boolean
}) {
    const { states, projectKey, people, labels, openItem } = usePanel()
    const state = referenceState(row, states)
    const key = (row.projectKey ?? projectKey) + "-" + row.number
    return (
        <PreviewLink
            compact={compact}
            href={
                (row.projectKey ? "/projects/" + encodeURIComponent(row.projectKey) : "") +
                "?item=" +
                key
            }
            onOpen={row.projectKey ? undefined : () => openItem(row.id)}
            preview={
                <>
                    <div className="flex w-full items-center gap-2 border-b pb-2 font-semibold text-ink-faint">
                        <RelationIcon label={label} />
                        {label}
                    </div>
                    <ItemPreview
                        item={row}
                        itemKey={key}
                        state={state}
                        people={people}
                        labels={labels}
                    />
                </>
            }
        >
            {chip && (
                <span
                    className="inline-flex items-center border-r border-r-[color-mix(in_srgb,var(--k-ink-faint)_45%,transparent)] pr-1.25 text-ink-faint [&_svg]:size-3!"
                    data-relation={label}
                >
                    <RelationIcon label={label} />
                </span>
            )}
            <WorkflowIcon {...state} />
            <span className="shrink-0 text-xs text-ink-faint">{key}</span>
            <span className={chip ? "sr-only" : "truncate"}>
                {chip && label + " "}
                {row.title}
            </span>
            {row.archivedAt && <span className="text-ink-faint">Archived</span>}
        </PreviewLink>
    )
}

/** A link this person may not open: its kind and key, without the title. */
export function LockedLink({
    entry,
    compact = false,
}: {
    entry: RestrictedRef
    compact?: boolean
}) {
    const { items, id, projectKey } = usePanel()
    const planning = items.find((one) => one.id === id)
    return (
        <RestrictedLink
            entry={entry}
            compact={compact}
            itemKey={projectKey + "-" + planning?.number}
        />
    )
}

export function TargetDisplay({ row }: { row: RelatedItem }) {
    const { states, projectKey } = usePanel()
    return (
        <>
            <WorkflowIcon {...referenceState(row, states)} />
            <span className="shrink-0 text-xs text-ink-faint">
                {row.projectKey ?? projectKey}-{row.number}
            </span>
            <span className="truncate">{row.title}</span>
        </>
    )
}
