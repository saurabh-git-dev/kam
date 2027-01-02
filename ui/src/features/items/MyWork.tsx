import type { MyWorkRow } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import {
    Chip,
    Empty,
    EmptyContent,
    EmptyDescription,
    EmptyHeader,
    EmptyMedia,
    EmptyTitle,
} from "@kam/ui"
import { WorkflowIcon } from "@kam/ui/workflow"
import { ListChecks } from "@kam/ui/icons"
import { AppLink } from "../../shared/components/AppLink"
import { LoadingAssigned } from "../../shared/components/LoadingPages"
import { myWorkOptions } from "../../shared/api/hooks/inbox"
import { isClosed, isOverdue, today } from "../../shared/lib/dates"
import { DueDate } from "./DueDate"
import { Priority } from "./Priority"

type Assigned = MyWorkRow

const groups = ["Overdue", "Due this week", "Later", "No date", "Done"] as const

function weekEnd() {
    const day = new Date()
    day.setDate(day.getDate() + 6)
    return [
        day.getFullYear(),
        String(day.getMonth() + 1).padStart(2, "0"),
        String(day.getDate()).padStart(2, "0"),
    ].join("-")
}

function groupOf(item: Assigned, end: string): (typeof groups)[number] {
    if (isClosed(item.stateGroup)) return "Done"
    if (!item.dueDate) return "No date"
    if (isOverdue(item.dueDate, item.stateGroup)) return "Overdue"
    return item.dueDate >= today() && item.dueDate <= end ? "Due this week" : "Later"
}

/** The status icon of each kind of status, as the board draws it, since a row here carries only the kind. */
const kindIcons: Record<string, [icon: string, tone: string]> = {
    backlog: ["backlog", "text-ink-faint"],
    unstarted: ["circle", "text-ink-faint"],
    started: ["progress", "text-warn"],
    completed: ["done", "text-ok"],
    cancelled: ["cancel", "text-bad"],
}

function AssignedRow({ item }: { item: Assigned }) {
    const key = item.projectKey + "-" + item.number
    const [icon, tone] = kindIcons[item.stateGroup] ?? kindIcons.unstarted
    return (
        <li className="border-b border-line last:border-b-0">
            <AppLink
                className="flex h-row items-center gap-2.5 px-4 text-sm hover:bg-hover"
                href={"/projects/" + item.projectKey + "?item=" + key}
            >
                <Priority value={item.priority} compact />
                <span className="w-16 shrink-0 text-xs text-ink-faint">{key}</span>
                <span title={item.state} className="flex shrink-0">
                    <WorkflowIcon icon={icon} size={14} className={tone} />
                </span>
                <span className="min-w-0 flex-1 truncate font-medium">{item.title}</span>
                <span className="flex shrink-0 items-center gap-2 text-xs text-ink-faint">
                    <span className="max-sm:hidden">{item.state}</span>
                    {item.dueDate && (
                        <DueDate dueDate={item.dueDate} stateGroup={item.stateGroup} />
                    )}
                    <Chip variant="meta" className="max-w-40 max-md:hidden">
                        <span className="truncate">{item.projectName}</span>
                    </Chip>
                </span>
            </AppLink>
        </li>
    )
}

export function MyWork({ workspace }: { workspace: string }) {
    const assigned = useQuery(myWorkOptions(workspace))
    if (assigned.isPending) return <LoadingAssigned />
    if (assigned.error)
        return <p role="alert">Could not load assigned items. Reload the page to try again.</p>
    if (!assigned.data?.length)
        return (
            <Empty className="mt-6">
                <EmptyHeader>
                    <EmptyMedia variant="icon">
                        <ListChecks />
                    </EmptyMedia>
                    <EmptyTitle>Nothing is assigned to you</EmptyTitle>
                    <EmptyDescription>Items you are assigned to appear here.</EmptyDescription>
                </EmptyHeader>
                <EmptyContent>
                    <AppLink
                        href="/projects"
                        className="font-medium text-primary-text hover:underline"
                    >
                        Go to Projects
                    </AppLink>
                </EmptyContent>
            </Empty>
        )
    const end = weekEnd()
    return (
        <section className="overflow-clip rounded-lg border border-line">
            {groups.map((group) => {
                const items = assigned.data.filter((item) => groupOf(item, end) === group)
                if (!items.length) return null
                return (
                    <div key={group} className="border-line not-first:border-t">
                        <h2
                            className={
                                "sticky top-0 z-1 flex h-row items-center gap-2 border-b border-line bg-sub px-4 text-sm font-semibold " +
                                (group === "Overdue" ? "text-bad" : "text-ink")
                            }
                        >
                            {group}
                            <span className="font-medium text-ink-faint">{items.length}</span>
                        </h2>
                        <ul>
                            {items.map((item) => (
                                <AssignedRow key={item.id} item={item} />
                            ))}
                        </ul>
                    </div>
                )
            })}
        </section>
    )
}
