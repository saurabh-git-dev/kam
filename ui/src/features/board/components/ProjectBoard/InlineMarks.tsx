import { CalendarDays, Tag, UserRound } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import { Faces, type Someone } from "../../../../shared/components/People"
import { dayText } from "../../../../shared/lib/dates"
import type { State } from "../../../items/boardDisplay"

export function StatusMark({ state, text = state?.name }: { state?: State; text?: string }) {
    return (
        <>
            {state && <WorkflowIcon {...state} size={14} />}
            <span className="truncate">{text}</span>
        </>
    )
}

export function PeopleMark({ people, text }: { people: Someone[]; text?: string }) {
    if (!people.length) return <UserRound size={14} aria-hidden />
    return (
        <>
            <Faces people={people} />
            {text && <span className="truncate">{text}</span>}
        </>
    )
}

export function LabelsMark({ names, always = false }: { names: string[]; always?: boolean }) {
    return (
        <>
            <Tag size={14} aria-hidden />
            {(names.length > 0 || always) && (
                <span className="truncate">
                    {names.length === 1
                        ? names[0]
                        : names.length
                          ? names.length + " labels"
                          : "None"}
                </span>
            )}
        </>
    )
}

export function DueMark({ start, due, text }: { start?: string; due?: string; text?: string }) {
    // A due day alone reads as that day, as the playground's cards show it; a start adds "start →".
    const days =
        text ??
        (start ? dayText(start) + " →" + (due ? " " + dayText(due) : "") : due ? dayText(due) : "")
    return (
        <>
            <CalendarDays size={14} aria-hidden />
            {days && <span className="truncate">{days}</span>}
        </>
    )
}
