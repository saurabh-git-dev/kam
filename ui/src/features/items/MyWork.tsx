import type { MyWorkRow } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@kam/ui"
import { ListChecks } from "@kam/ui/icons"
import { AppLink } from "../../shared/components/AppLink"
import { LoadingRows } from "../../shared/components/Loading"
import { myWorkOptions } from "../../shared/api/hooks/inbox"
import { isClosed, isOverdue, today } from "../../shared/lib/dates"
import { DueDate } from "./DueDate"
import { Priority } from "./WorkUI"

type Assigned = MyWorkRow

const groups = ["Overdue", "Due this week", "Later", "No date", "Done"] as const

// The day six days from now, written like the stored due dates (2026-12-31).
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

export function MyWork({ workspace }: { workspace: string }) {
    const assigned = useQuery(myWorkOptions(workspace))
    if (assigned.isPending) return <LoadingRows label="Loading assigned items" />
    if (assigned.error)
        return <p role="alert">Could not load assigned items. Reload the page to try again.</p>
    if (!assigned.data?.length)
        return (
            <Empty className="mt-6 border">
                <EmptyHeader>
                    <EmptyMedia variant="icon">
                        <ListChecks />
                    </EmptyMedia>
                    <EmptyTitle>Nothing is assigned to you</EmptyTitle>
                    <EmptyDescription>Items you are assigned to appear here.</EmptyDescription>
                </EmptyHeader>
                <EmptyContent>
                    <AppLink href="/projects" className="font-medium text-accent hover:underline">
                        Go to Projects
                    </AppLink>
                </EmptyContent>
            </Empty>
        )
    const end = weekEnd()
    return (
        <section>
            {groups.map((group) => {
                const items = assigned.data.filter((item) => groupOf(item, end) === group)
                if (!items.length) return null
                return (
                    <div key={group} className="mb-6">
                        <h2
                            className={
                                "text-xs font-semibold " +
                                (group === "Overdue" ? "text-red-300" : "text-muted")
                            }
                        >
                            {group} <span className="font-normal">{items.length}</span>
                        </h2>
                        <ul>
                            {items.map((item) => (
                                <li key={item.id} className="border-b border-line py-3">
                                    <AppLink
                                        className="font-medium hover:underline"
                                        href={
                                            "/projects/" +
                                            item.projectKey +
                                            "?item=" +
                                            item.projectKey +
                                            "-" +
                                            item.number
                                        }
                                    >
                                        {item.projectKey}-{item.number} · {item.title}
                                    </AppLink>
                                    <p className="flex flex-wrap items-center gap-x-1.5 text-sm text-muted">
                                        <span>{item.projectName}</span>
                                        <span>· {item.state}</span>
                                        {item.priority !== "none" && (
                                            <span>
                                                · <Priority value={item.priority} />
                                            </span>
                                        )}
                                        {item.dueDate && (
                                            <span>
                                                ·{" "}
                                                <DueDate
                                                    dueDate={item.dueDate}
                                                    stateGroup={item.stateGroup}
                                                />
                                            </span>
                                        )}
                                    </p>
                                </li>
                            ))}
                        </ul>
                    </div>
                )
            })}
        </section>
    )
}
