import { CalendarDays, Link2, MessageSquare, Paperclip } from "@kam/ui/icons"
import type { ReactNode } from "react"
import { dayText, isOverdue } from "../../../../shared/lib/dates"
import {
    referenceState,
    type Item,
    type Property,
    type RelatedItem,
    type State,
} from "../../boardDisplay"
import type { Cycle } from "../../PlanningPreview"
import { RelationIcon } from "../../RelationIcon"
import type { DevelopmentLink } from "../Development"
import { DevelopmentChip } from "./DevelopmentChip"
import { chipLooks, DetailChip } from "./DetailChip"
import { PlanChip, RelatedRows } from "./Related"
import { Resources } from "./Resources"
import { RestrictedLink, type RestrictedRef } from "./RestrictedLink"
import { cn } from "@kam/ui"

export { RestrictedLink, type RestrictedRef } from "./RestrictedLink"

/** Which display property shows a link to an item the person can't open. */
const restrictedProperty: Record<RestrictedRef["direction"], Property> = {
    Parent: "parent",
    "Sub-item": "children",
    Blocks: "blockers",
    "Blocked by": "blockers",
}

const row = cn("flex flex-wrap items-center gap-1.5 text-[11px] empty:hidden")

/** The chips under a card's title: its labels and plans, then its links, comments and files. */
export function CardDetails({
    item,
    restricted,
    items,
    states,
    projectKey,
    byId,
    childrenByParent,
    links,
    shows,
    url,
    openItem,
    cycle,
    module,
    labels,
}: {
    item: Item
    restricted: RestrictedRef[]
    items: Item[]
    states: State[]
    projectKey: string
    byId: Map<string, RelatedItem>
    childrenByParent: Map<string, RelatedItem[]>
    links: DevelopmentLink[]
    shows: (property: Property) => boolean
    url: string
    openItem: (id: string) => void
    cycle?: Cycle
    module?: { id: string; name: string }
    labels: ReactNode
}) {
    const parent = item.parentId ? byId.get(item.parentId) : undefined
    const parentKey = parent && (parent.projectKey ?? projectKey) + "-" + parent.number
    const children = childrenByParent.get(item.id) ?? []
    const blockers = (item.blockerIds ?? []).flatMap((id) => byId.get(id) ?? [])
    const done = children.filter(
        (c) => referenceState(c, states)?.stateGroup === "completed",
    ).length
    const rows = { states, projectKey, openItem }
    const plans = { items, states, projectKey }
    return (
        <>
            <div className={row}>
                {labels}
                {shows("module") && module && <PlanChip plan={module} kind="module" {...plans} />}
                {shows("cycle") && cycle && <PlanChip plan={cycle} kind="cycle" {...plans} />}
            </div>
            <div className={"gap-1 text-muted " + row}>
                {restricted.map(
                    (entry) =>
                        shows(restrictedProperty[entry.direction]) && (
                            <RestrictedLink
                                compact
                                key={entry.direction + entry.displayKey}
                                entry={entry}
                                itemKey={projectKey + "-" + item.number}
                            />
                        ),
                )}
                {shows("parent") && parent && (
                    <DetailChip
                        look="plain"
                        label={"Parent · " + parentKey}
                        icon={<RelationIcon label="Parent" />}
                        value={parentKey}
                    >
                        <RelatedRows title="Parent" rows={[parent]} {...rows} />
                    </DetailChip>
                )}
                {shows("blockers") && blockers.length > 0 && (
                    <DetailChip
                        look="plain"
                        label={"Blocked by · " + blockers.length}
                        icon={<RelationIcon label="Blocked by" />}
                        value={blockers.length}
                    >
                        <RelatedRows title="Active blockers" rows={blockers} {...rows} />
                    </DetailChip>
                )}
                {shows("children") && children.length > 0 && (
                    <DetailChip
                        look="plain"
                        label={"Sub-items · " + done + " of " + children.length + " completed"}
                        icon={<RelationIcon label="Sub-item" />}
                        value={done + "/" + children.length}
                    >
                        <RelatedRows title="Sub-items" rows={children} {...rows} />
                    </DetailChip>
                )}
                {shows("comments") && !!item.commentCount && (
                    <button
                        type="button"
                        className={chipLooks.plain}
                        title={"Comments · " + item.commentCount}
                        aria-label={"Comments · " + item.commentCount}
                        onClick={() => openItem(item.id)}
                    >
                        <MessageSquare size={13} />
                        {item.commentCount}
                    </button>
                )}
                {shows("attachments") && !!item.attachmentCount && (
                    <DetailChip
                        look="plain"
                        label={"Attachments · " + item.attachmentCount}
                        icon={<Paperclip size={13} />}
                        value={item.attachmentCount}
                    >
                        <Resources url={url} files />
                    </DetailChip>
                )}
                {shows("links") && !!item.linkCount && (
                    <DetailChip
                        look="plain"
                        label={"Links · " + item.linkCount}
                        icon={<Link2 size={13} />}
                        value={item.linkCount}
                    >
                        <Resources url={url} files={false} />
                    </DetailChip>
                )}
                {shows("development") && links.length > 0 && <DevelopmentChip links={links} />}
            </div>
        </>
    )
}

/** A card's start and due dates, red when it is overdue. Next to the key it has no border. */
export function CardDates({ item, stateGroup }: { item: Item; stateGroup?: string }) {
    const { startDate: start, dueDate: due } = item
    if (!start && !due) return null
    return (
        <DetailChip
            label={[start && "Starts " + dayText(start), due && "Due " + dayText(due)]
                .filter(Boolean)
                .join(" · ")}
            icon={<CalendarDays size={13} />}
            className={
                "in-data-[slot=card-id]:min-w-0 in-data-[slot=card-id]:border-transparent in-data-[slot=card-id]:px-0.5 in-data-[slot=card-id]:py-px " +
                (isOverdue(due, stateGroup) ? "text-rose-600 dark:text-rose-400" : "")
            }
            value={[start ? dayText(start) : "", due ? dayText(due) : ""]
                .filter(Boolean)
                .join(" → ")}
        >
            <strong>Dates</strong>
            {start && <span>Starts {dayText(start)}</span>}
            {due && <span>Due {dayText(due)}</span>}
        </DetailChip>
    )
}
