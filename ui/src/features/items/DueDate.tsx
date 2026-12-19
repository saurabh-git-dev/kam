import { dayText, isOverdue } from "../../shared/lib/dates"

export function DueDate({ dueDate, stateGroup }: { dueDate: string; stateGroup?: string }) {
    if (!dueDate) return null
    const late = isOverdue(dueDate, stateGroup)
    return (
        <span className={late ? "font-medium text-red-300" : ""}>
            <time dateTime={dueDate}>Due {dayText(dueDate)}</time>
            {late && " · Overdue"}
        </span>
    )
}
