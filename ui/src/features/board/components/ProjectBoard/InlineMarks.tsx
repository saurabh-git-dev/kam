import { CalendarDays, Tag, UserRound } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import { Faces, type Someone } from "../../../../shared/components/People"
import { dayText } from "../../../../shared/lib/dates"
import type { State } from "../../../items/boardDisplay"

/** A status as its icon and name. */
export function StatusMark({ state, text = state?.name }: { state?: State; text?: string }) {
    return (
        <>
            {state && <WorkflowIcon {...state} size={13} />}
            <span className="truncate">{text}</span>
        </>
    )
}

/** The people an item is assigned to as their faces, or a person icon when there are none. */
export function PeopleMark({ people, text }: { people: Someone[]; text?: string }) {
    if (!people.length) return <UserRound size={14} aria-hidden />
    return (
        <>
            <Faces people={people} />
            {text && <span className="truncate">{text}</span>}
        </>
    )
}

/** Labels as a tag icon, with the name of one label or how many there are. */
export function LabelsMark({ names, always = false }: { names: string[]; always?: boolean }) {
    return (
        <>
            <Tag size={13} aria-hidden />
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

/**
 * Dates as a calendar icon and an arrow from start to due: "29 Dec → 5 Jan", "29 Dec →" with a start only, and
 * "→ 5 Jan" with a due day only. The icon alone when there are none.
 */
export function DueMark({ start, due, text }: { start?: string; due?: string; text?: string }) {
    const days =
        text ??
        (start || due
            ? (start ? dayText(start) + " " : "") + "→" + (due ? " " + dayText(due) : "")
            : "")
    return (
        <>
            <CalendarDays size={13} aria-hidden />
            {days && <span className="truncate">{days}</span>}
        </>
    )
}
