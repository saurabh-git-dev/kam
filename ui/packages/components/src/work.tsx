import {
    Bug,
    CalendarDays,
    CalendarClock,
    ChevronRight,
    Circle,
    CircleCheck,
    CircleDashed,
    CircleX,
    CircleFadingArrowUp,
    Ellipsis,
    UserRound,
    SquareCheck,
    Layers,
    FileText,
    Repeat2,
    Network,
    Paperclip,
    CircleGauge,
    type LucideIcon,
} from "lucide-react"
import type { ReactNode } from "react"
import { cn } from "cn"
import { Button } from "./ui/button"
import { Progress } from "./ui/progress"
import { PriorityIcon } from "./workflow"
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from "./ui/dropdown-menu"
import { Popover, PopoverTrigger, PopoverContent } from "./ui/popover"

export type WorkState = {
    label: string
    kind: "backlog" | "todo" | "active" | "done" | "cancelled"
}
export type WorkLabel = { name: string; color: string }
export type Work = {
    id: string
    title: string
    state: WorkState
    priority: "Urgent" | "High" | "Medium" | "Low" | "None"
    owner?: string
    due?: string
    overdue?: boolean
    labels?: WorkLabel[]
    type?: "Task" | "Bug" | "Feature" | "Document"
    cycle?: string
    subtasks?: number
    attachments?: number
}

export function PropertyChip({
    children,
    icon: Icon,
    tone,
    title,
}: {
    children: ReactNode
    icon?: LucideIcon
    tone?: string
    title?: string
}) {
    return (
        <span
            title={title}
            className="inline-flex h-5.5 max-w-full items-center gap-1.5 rounded-[5px] border bg-background px-1.5 text-[11px] leading-none font-medium whitespace-nowrap text-foreground/85"
        >
            {Icon && <Icon aria-hidden className={cn("size-3.5 shrink-0", tone)} />}
            {children}
        </span>
    )
}

export function LabelChip({ label }: { label: WorkLabel }) {
    return (
        <PropertyChip title={label.name}>
            <span
                className="size-2 shrink-0 rounded-full ring-1 ring-black/5"
                style={{ backgroundColor: label.color }}
            />
            <span className="max-w-28 truncate">{label.name}</span>
        </PropertyChip>
    )
}

export function LabelStack({ labels, limit = 2 }: { labels: WorkLabel[]; limit?: number }) {
    return (
        <>
            {labels.slice(0, limit).map((label) => (
                <LabelChip key={label.name} label={label} />
            ))}
            {labels.length > limit && (
                <Popover>
                    <PopoverTrigger
                        aria-label={"Show " + (labels.length - limit) + " more labels"}
                        className="h-5.5 cursor-pointer rounded-[5px] border bg-background px-1.5 text-[11px] hover:bg-accent"
                    >
                        +{labels.length - limit}
                    </PopoverTrigger>
                    <PopoverContent className="w-52">
                        <div className="flex flex-wrap gap-1.5">
                            {labels.slice(limit).map((label) => (
                                <LabelChip key={label.name} label={label} />
                            ))}
                        </div>
                    </PopoverContent>
                </Popover>
            )}
        </>
    )
}

const statusIcons = {
    backlog: [CircleDashed, "text-muted-foreground"],
    todo: [Circle, "text-slate-400"],
    active: [CircleFadingArrowUp, "text-amber-500"],
    done: [CircleCheck, "text-emerald-600 dark:text-emerald-400"],
    cancelled: [CircleX, "text-rose-500"],
} as const
export function StatusBadge({ state }: { state: WorkState }) {
    const [icon, tone] = statusIcons[state.kind]
    return (
        <PropertyChip icon={icon} tone={tone}>
            {state.label}
        </PropertyChip>
    )
}

export function PriorityBadge({ priority }: Pick<Work, "priority">) {
    return (
        <PropertyChip>
            <PriorityIcon value={priority.toLowerCase()} size={13} />
            {priority}
        </PropertyChip>
    )
}

export function PersonAvatar({ name }: { name?: string }) {
    const colors = [
        "bg-violet-100 text-violet-800",
        "bg-sky-100 text-sky-800",
        "bg-amber-100 text-amber-900",
        "bg-teal-100 text-teal-800",
    ]
    return (
        <span
            title={name || "Unassigned"}
            role="img"
            aria-label={name || "Unassigned"}
            className={cn(
                "inline-grid size-5.5 shrink-0 place-items-center rounded-full text-[10px] font-semibold",
                name
                    ? colors[name.charCodeAt(0) % colors.length]
                    : "border border-dashed text-muted-foreground",
            )}
        >
            {name ? (
                name
                    .trim()
                    .split(/\s+/)
                    .slice(0, 2)
                    .map((v) => v[0])
                    .join("")
                    .toUpperCase()
            ) : (
                <UserRound size={12} />
            )}
        </span>
    )
}

export const fields = [
    "State",
    "Priority",
    "Due date",
    "Assignee",
    "Labels",
    "Cycle",
    "Subtasks",
    "Attachments",
] as const
export type WorkField = (typeof fields)[number]
export function WorkProperties({
    item,
    visible = fields,
    limit,
}: {
    item: Work
    visible?: readonly WorkField[]
    limit?: number
}) {
    const show = (field: WorkField) => visible.includes(field)
    return (
        <div className="flex min-w-0 flex-wrap items-center gap-1.5 empty:hidden">
            {show("State") && <StatusBadge state={item.state} />}
            {show("Priority") && <PriorityBadge priority={item.priority} />}
            {show("Due date") && item.due && (
                <PropertyChip
                    icon={item.overdue ? CalendarClock : CalendarDays}
                    tone={item.overdue ? "text-rose-500" : "text-muted-foreground"}
                >
                    <span className={item.overdue ? "text-rose-700 dark:text-rose-300" : ""}>
                        {item.overdue && <span className="sr-only">Overdue </span>}
                        {item.due}
                    </span>
                </PropertyChip>
            )}
            {show("Assignee") && <PersonAvatar name={item.owner} />}
            {show("Labels") && item.labels && <LabelStack labels={item.labels} limit={limit} />}
            {show("Cycle") && item.cycle && (
                <PropertyChip icon={Repeat2} tone="text-indigo-500">
                    {item.cycle}
                </PropertyChip>
            )}
            {show("Subtasks") && !!item.subtasks && (
                <PropertyChip icon={Network} tone="text-muted-foreground" title="Subtasks">
                    {item.subtasks}
                    <span className="sr-only"> subtasks</span>
                </PropertyChip>
            )}
            {show("Attachments") && !!item.attachments && (
                <PropertyChip icon={Paperclip} title="Attachments">
                    {item.attachments}
                    <span className="sr-only"> attachments</span>
                </PropertyChip>
            )}
        </div>
    )
}

const types = {
    Task: [SquareCheck, "text-sky-500"],
    Feature: [Layers, "text-violet-500"],
    Document: [FileText, "text-teal-600"],
    Bug: [Bug, "text-rose-500"],
} as const
export function WorkIdentifier({ item }: { item: Work }) {
    const [Icon, tone] = types[item.type ?? "Task"]
    return (
        <span
            className="flex shrink-0 items-center gap-1.5 text-xs font-medium text-muted-foreground"
            title={item.type}
        >
            <Icon size={14} className={tone} />
            <span className="sr-only">{item.type}</span>
            {item.id}
        </span>
    )
}

type WorkProps = {
    item: Work
    states: WorkState[]
    visible?: readonly WorkField[]
    onMove: (state: WorkState) => void
    onOpen: () => void
}
function MoveMenu({ item, states, onMove }: WorkProps) {
    return (
        <DropdownMenu>
            <DropdownMenuTrigger
                render={<Button variant="ghost" size="icon-xs" aria-label={"Move " + item.id} />}
            >
                <Ellipsis />
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="min-w-40">
                {states.map((state) => (
                    <DropdownMenuItem
                        key={state.label}
                        disabled={state.label === item.state.label}
                        onSelect={() => onMove(state)}
                    >
                        Move to {state.label}
                    </DropdownMenuItem>
                ))}
            </DropdownMenuContent>
        </DropdownMenu>
    )
}

export function WorkCard(props: WorkProps) {
    const { item, onOpen, visible } = props
    return (
        <article className="space-y-2 rounded-lg border bg-background px-3 py-2.5 shadow-xs transition-colors hover:border-foreground/25">
            <div className="flex items-center justify-between">
                <WorkIdentifier item={item} />
                <MoveMenu {...props} />
            </div>
            <button
                className="block w-full cursor-pointer pb-0.5 text-left text-sm/5 font-medium wrap-anywhere hover:text-primary"
                onClick={onOpen}
            >
                {item.title}
            </button>
            <WorkProperties item={item} visible={visible} />
        </article>
    )
}

export function WorkRow(props: WorkProps) {
    const { item, onOpen, visible } = props
    return (
        <article className="flex flex-wrap items-center gap-x-3 gap-y-2 bg-background px-3 py-2 hover:bg-muted/50">
            <WorkIdentifier item={item} />
            <button
                className="min-w-40 flex-1 cursor-pointer text-left text-[13px] font-medium wrap-anywhere hover:text-primary"
                onClick={onOpen}
            >
                {item.title}
            </button>
            <WorkProperties item={item} visible={visible} limit={1} />
            <MoveMenu {...props} />
        </article>
    )
}

export function PlanningSummary({
    title,
    period,
    total,
    completed,
    onOpen,
}: {
    title: string
    period: string
    total: number
    completed: number
    onOpen: () => void
}) {
    const percent = total ? Math.round((100 * completed) / total) : 0
    return (
        <section className="space-y-3 rounded-xl border bg-background p-4">
            <button
                onClick={onOpen}
                className="flex w-full cursor-pointer items-center justify-between text-left font-semibold hover:text-primary"
            >
                <span className="flex items-center gap-2">
                    <CircleGauge className="text-primary" size={17} />
                    {title}
                </span>
                <ChevronRight size={16} />
            </button>
            <div className="flex flex-wrap justify-between gap-2 text-xs text-muted-foreground">
                <span>{period}</span>
                <span>
                    {completed} of {total} done · {percent}%
                </span>
            </div>
            <Progress aria-label={title} value={percent} />
        </section>
    )
}
