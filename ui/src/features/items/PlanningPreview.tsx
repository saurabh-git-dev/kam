import { AppLink } from "../../shared/components/AppLink"
import type { ReactNode } from "react"
import { Tooltip, TooltipContent, TooltipTrigger, cn } from "@kam/ui"
import { Chip, Priority } from "./WorkUI"
import { Fragment } from "react"
import { Faces, Name, type Someone } from "../../shared/components/People"
import { Box, CalendarDays, RefreshCw } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import { dayText, today } from "../../shared/lib/dates"
import type { Item, State, RelatedItem } from "./boardDisplay"

type Plan = { id: string; name: string }
export type Cycle = Plan & { startsOn: string; endsOn: string }

function phaseOf(cycle: Cycle, day: string) {
    if (day < cycle.startsOn) return "Upcoming"
    return day > cycle.endsOn ? "Ended" : "Active"
}

/** A cycle or module at a glance: its dates, its progress and its first items. */
export function PlanningPreview({
    plan,
    items,
    states,
    projectKey,
}: {
    plan: Plan | Cycle
    items: Pick<
        Item,
        "id" | "title" | "number" | "cycleId" | "moduleId" | "stateId" | "archivedAt"
    >[]
    states: State[]
    projectKey: string
}) {
    const cycle = "startsOn" in plan ? plan : null
    const phase = cycle && phaseOf(cycle, today())
    const byState = new Map(states.map((state) => [state.id, state]))
    const linked = items.filter((item) => (cycle ? item.cycleId : item.moduleId) === plan.id)
    // Match the planners, including archived work and excluding cancelled work from progress.
    const cancelled = linked.filter(
        (item) => byState.get(item.stateId)?.stateGroup === "cancelled",
    ).length
    const done = linked.filter(
        (item) => byState.get(item.stateId)?.stateGroup === "completed",
    ).length
    const total = linked.length - cancelled
    const percent = total ? Math.round((100 * done) / total) : 0
    return (
        <div className="grid w-full min-w-0 gap-2.5">
            <div className="flex items-center gap-1.5 text-xs text-muted">
                {cycle ? (
                    <RefreshCw size={14} className="text-accent" />
                ) : (
                    <Box size={14} className="text-accent" />
                )}
                {cycle ? "Cycle" : "Module"}
                {phase && (
                    <span className="ml-auto rounded-sm bg-muted px-1.5 py-0.5">{phase}</span>
                )}
            </div>
            <strong className="text-sm wrap-break-word">{plan.name}</strong>
            {cycle && (
                <div className="flex items-center gap-1.5 text-muted">
                    <CalendarDays size={13} />
                    {dayText(cycle.startsOn)} – {dayText(cycle.endsOn)}
                </div>
            )}
            {total > 0 && (
                <div>
                    <div className="mb-1.5 flex justify-between">
                        <span>
                            {done} of {total} completed
                        </span>
                        <strong>{percent}%</strong>
                    </div>
                    <div className="h-1.5 overflow-hidden rounded-full bg-muted">
                        <div
                            className="h-full rounded-full bg-emerald-500"
                            style={{ width: percent + "%" }}
                        />
                    </div>
                </div>
            )}
            <div className="grid min-w-0 gap-2 border-t pt-2">
                <span className="text-muted">
                    {linked.length} work {linked.length === 1 ? "item" : "items"}
                    {cancelled > 0 && " · " + cancelled + " cancelled"}
                </span>
                {linked.slice(0, 3).map((item) => (
                    <div key={item.id} className="flex min-w-0 items-center gap-1.5">
                        <WorkflowIcon {...byState.get(item.stateId)} />
                        <span className="shrink-0 text-muted">
                            {projectKey}-{item.number}
                        </span>
                        <span className="truncate">{item.title}</span>
                        {item.archivedAt && <span className="text-muted">Archived</span>}
                    </div>
                ))}
                {linked.length > 3 && <span className="text-muted">+{linked.length - 3} more</span>}
            </div>
        </div>
    )
}
const shared = cn(
    "flex min-w-0 items-center gap-1.75 overflow-hidden rounded-md text-[13px] font-medium hover:bg-soft hover:text-(--link) focus-visible:bg-soft focus-visible:text-(--link) [&_svg]:size-3.75",
)
const look = shared + " w-full px-1.5 py-1.75"
const compactLook = shared + " w-fit max-w-full px-1.25 py-0.75 text-(--link)"

/** A link to an item or a plan that shows its preview on hover; a plain click opens it in place. */
export function PreviewLink({
    href,
    preview,
    children,
    onOpen,
    compact,
}: {
    href: string
    preview: ReactNode
    children: ReactNode
    onOpen?: () => void
    compact?: boolean
}) {
    return (
        <Tooltip delay={250}>
            <TooltipTrigger
                render={<AppLink href={href} />}
                // "preview-link" and "compact" are what the open item and the link previews know these by.
                className={compact ? "preview-link compact " + compactLook : "preview-link " + look}
                onClick={(e) => {
                    if (!onOpen || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return
                    e.preventDefault()
                    onOpen()
                }}
            >
                {children}
            </TooltipTrigger>
            <TooltipContent
                side={compact ? "bottom" : "left"}
                sideOffset={10}
                className="z-110 max-h-(--available-height,90dvh) w-[min(294px,calc(100vw-24px))] max-w-none flex-col items-stretch gap-2.5 overflow-auto rounded-[10px] bg-popover p-3.5 wrap-anywhere text-popover-foreground shadow-[0_10px_32px_#0003,0_0_0_1px_var(--border)] [&>.rotate-45]:hidden"
            >
                {preview}
            </TooltipContent>
        </Tooltip>
    )
}
/** A work item at a glance: its status, labels, people and dates. */
export function ItemPreview({
    item,
    state,
    itemKey,
    labels,
    people,
}: {
    item: RelatedItem
    state?: State
    itemKey: string
    labels: State[]
    people: { id: string; name: string; email: string }[]
}) {
    const assigned: Someone[] =
        item.projectKey !== undefined
            ? item.assignees.map((name) => ({ name }))
            : people.filter((person) => item.assigneeIds.includes(person.id))
    return (
        <div className="grid w-full min-w-0 gap-2.5">
            <div className="flex flex-wrap items-center gap-2 text-muted">
                <span>{itemKey}</span>
                {item.archivedAt && "Archived"}
                {state && (
                    <span className="ml-auto">
                        <Chip entry={state} />
                    </span>
                )}
            </div>
            <strong className="text-sm wrap-break-word">{item.title}</strong>
            <div className="flex flex-wrap items-center gap-1.5">
                <Priority value={item.priority} />
                {labels
                    .filter((l) => item.projectKey === undefined && item.labelIds.includes(l.id))
                    .map((l) => (
                        <Chip key={l.id} entry={l} />
                    ))}
            </div>
            <div className="flex items-center gap-2 border-t pt-2 text-muted">
                <Faces people={assigned} />
                <span className="wrap-break-word">
                    {assigned.length
                        ? assigned.map((one, i) => (
                              <Fragment key={i}>
                                  {i > 0 && ", "}
                                  <Name {...one} />
                              </Fragment>
                          ))
                        : "Unassigned"}
                </span>
            </div>
            {(item.startDate || item.dueDate) && (
                <div className="flex flex-wrap items-center gap-1.5 text-muted">
                    <CalendarDays size={13} />
                    {item.startDate && "Starts " + dayText(item.startDate)}
                    {item.startDate && item.dueDate && " · "}
                    {item.dueDate && "Due " + dayText(item.dueDate)}
                </div>
            )}
        </div>
    )
}
