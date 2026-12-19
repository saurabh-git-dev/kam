import {
    CircleDashed,
    Circle,
    CircleDot,
    CircleCheck,
    CircleX,
    Inbox,
    Ban,
    PauseCircle,
    MessageCircleQuestion,
    Eye,
    Copy,
    type LucideIcon,
} from "lucide-react"
export type Mark = [string, LucideIcon, string]
const states: Mark[] = [
    ["Backlog", CircleDashed, "#8491a6"],
    ["Todo", Circle, "#4285eb"],
    ["In Progress", CircleDot, "#e69a12"],
    ["Done", CircleCheck, "#12a473"],
    ["Cancelled", CircleX, "#e05c65"],
]
const labels: Mark[] = [
    ["Triage", Inbox, "#9270ec"],
    ["Blocked", Ban, "#ed5264"],
    ["On Hold", PauseCircle, "#e58c23"],
    ["Needs Information", MessageCircleQuestion, "#4285eb"],
    ["Review", Eye, "#a05bda"],
    ["Duplicate", Copy, "#728196"],
]
export const names = ["Alex Rivera", "Kai Morgan", "Jamie Lee", "Nora Shah"]
export const priorities: Record<string, string> = {
    Urgent: "#ef485c",
    High: "#f19127",
    Medium: "#daa916",
    Low: "#5597ec",
    "No priority": "#8694a7",
}
export function formatDate(iso: string, year = false) {
    if (!iso) return ""
    return new Date(iso + "T12:00:00").toLocaleDateString("en-US", {
        month: "short",
        day: "numeric",
        year: year ? "numeric" : undefined,
    })
}
const people = ["AR", "KM", "JL", "NS"]
const colors = ["#2563ad", "#a74774", "#16776d", "#7851ba"]
type Item = {
    code: string
    id: number
    title: string
    state: number
    tags: number[]
    assignees: number[]
    startDate: string
    due: string
    priority: string
}
function Chip({ mark: [name, Icon, color] }: { mark: Mark }) {
    return (
        <span
            className="inline-flex items-center gap-1 rounded-md border px-1.5 py-0.5 text-[11px] font-medium whitespace-nowrap"
            style={{ backgroundColor: color + "12", borderColor: color + "40" }}
        >
            <Icon size={12} color={color} />
            {name}
        </span>
    )
}

export { states, labels, people, colors, Chip, type Item }

export function AssigneeStack({ ids, compact = false }: { ids: number[]; compact?: boolean }) {
    const size = compact
        ? "size-5 text-[9px] ring-1 ring-card"
        : "size-7 text-[10px] ring-2 ring-background"
    const fullNames = ids.map((id) => names[id]).join(", ")
    return (
        <span
            className={compact ? "flex -space-x-1" : "flex -space-x-1.5"}
            title={compact ? fullNames : undefined}
            aria-label={fullNames}
            role="img"
        >
            {ids.slice(0, 2).map((id) => (
                <span
                    key={id}
                    className={
                        "grid shrink-0 place-items-center rounded-full font-semibold text-white " +
                        size
                    }
                    style={{ backgroundColor: colors[id] }}
                >
                    {people[id]}
                </span>
            ))}
            {ids.length > 2 && (
                <span
                    className={
                        "grid shrink-0 place-items-center rounded-full bg-muted font-semibold text-foreground " +
                        size
                    }
                >
                    +{ids.length - 2}
                </span>
            )}
        </span>
    )
}
