import { DateText } from "../../shared/components/DateText"
import { isOverdue } from "../../shared/lib/dates"

export function DueDate({ dueDate, stateGroup }: { dueDate: string; stateGroup?: string }) {
    if (!dueDate) return null
    const late = isOverdue(dueDate, stateGroup)
    return (
        <span className={late ? "font-medium text-red-300" : ""}>
            Due <DateText day={dueDate} />
            {late && " · Overdue"}
        </span>
    )
}
