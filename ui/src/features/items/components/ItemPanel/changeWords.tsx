import { Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { Fragment, useState, type ReactNode } from "react"
import { dayText } from "../../../../shared/lib/dates"
import { isOneValue } from "../../netChanges"
import type { Entry } from "./context"
import { LabelMark, PersonMark, PriorityMark, StatusMark, TextMark } from "./ValueMarks"

const codeKinds: Record<string, string> = {
    pull_request: "a pull request",
    issue: "an issue",
    branch: "a branch",
    commit: "a commit",
}

export function listed(parts: ReactNode[]) {
    return parts.map((part, i) => (
        <Fragment key={i}>
            {i > 0 && (i === parts.length - 1 ? " and " : ", ")}
            {part}
        </Fragment>
    ))
}

type Named = { mark: ReactNode; name: string }

/** A set of people or labels in a sentence: past three, the rest as "+N more", which names them all on hover. */
function someOf(all: Named[]) {
    if (all.length <= 3) return listed(all.map((one) => one.mark))
    const rest = "+" + (all.length - 3) + " more"
    const more = (
        <Tooltip delay={250}>
            <TooltipTrigger
                render={
                    <button
                        type="button"
                        aria-label={rest}
                        className="underline decoration-dotted"
                    />
                }
            >
                {rest}
            </TooltipTrigger>
            <TooltipContent className="max-w-72">
                {all.map((one) => one.name).join(", ")}
            </TooltipContent>
        </Tooltip>
    )
    return listed([...all.slice(0, 3).map((one) => one.mark), more])
}

function valueMark(field: string, value: string) {
    if (field === "state") return <StatusMark name={value} />
    if (field === "priority") return <PriorityMark value={value} />
    if (field.endsWith(" date")) return <TextMark text={value ? dayText(value) : "none"} />
    return <TextMark text={value || "none"} />
}

/** "from Backlog to Review (4 moves)", where the count opens every step between. */
function Steps({ field, steps }: { field: string; steps: string[] }) {
    const [open, setOpen] = useState(false)
    const moves = steps.length - 1
    if (open)
        return (
            <>
                from{" "}
                {steps.map((step, i) => (
                    <Fragment key={i}>
                        {i > 0 && " → "}
                        {valueMark(field, step)}
                    </Fragment>
                ))}{" "}
                <button
                    type="button"
                    className="text-ink-faint hover:underline"
                    aria-expanded
                    onClick={() => setOpen(false)}
                >
                    (fewer)
                </button>
            </>
        )
    return (
        <>
            from {valueMark(field, steps[0])} to {valueMark(field, steps.at(-1)!)}
            {moves > 1 && (
                <>
                    {" "}
                    <button
                        type="button"
                        className="text-ink-faint hover:underline"
                        aria-expanded={false}
                        title={"Show every step: " + steps.join(" → ")}
                        onClick={() => setOpen(true)}
                    >
                        ({moves} moves)
                    </button>
                </>
            )}
        </>
    )
}

function oneValuePhrase(field: string, steps: string[]): ReactNode {
    const first = steps[0]
    const last = steps.at(-1)!
    const none = field === "priority" ? "none" : ""
    const name = field.startsWith("field:") ? field.slice(6) : field === "state" ? "status" : field
    if (field === "cycle" || field === "module") {
        if (!first && steps.length === 2) return <>added it to {valueMark(field, last)}</>
        if (!last && steps.length === 2) return <>removed it from {valueMark(field, first)}</>
        return (
            <>
                moved it <Steps field={field} steps={steps} />
            </>
        )
    }
    if (field === "state" && first)
        return (
            <>
                moved it <Steps field={field} steps={steps} />
            </>
        )
    if (first === none && steps.length === 2)
        return (
            <>
                set {name} to {valueMark(field, last)}
            </>
        )
    if (last === none && steps.length === 2)
        return (
            <>
                removed the {name} {valueMark(field, first)}
            </>
        )
    return (
        <>
            changed {name} <Steps field={field} steps={steps} />
        </>
    )
}

function otherPhrase({ field, oldValue, newValue }: Entry): ReactNode {
    if (field === "created") return "created this"
    if (field === "description")
        return newValue ? "edited the description" : "removed the description"
    if (field === "title")
        return (
            <>
                renamed it to <TextMark text={newValue} />
            </>
        )
    if (field === "code") {
        const what = codeKinds[oldValue] ?? "code"
        if (newValue === "completed")
            return "was completed by a merged " + what.split(" ").slice(1).join(" ")
        return (newValue === "unlinked" ? "unlinked " : "linked ") + what
    }
    if (field === "snooze" || field === "triage snooze")
        return newValue ? (
            <>
                snoozed it until <TextMark text={dayText(newValue.slice(0, 10))} />
            </>
        ) : (
            "ended the snooze"
        )
    if (field === "blocked")
        return newValue === "blocked"
            ? "marked it blocked by other work"
            : "marked it no longer blocked"
    if (field === "reminder")
        return (
            (newValue === "overdue"
                ? "reminded the people assigned that this is overdue"
                : "reminded the people assigned that this is due soon") +
            (oldValue ? " (" + oldValue + ")" : "")
        )
    if (field === "merge") return "merged it, but other work still blocks this item"
    if (field === "moved")
        return (
            <>
                moved it from project <TextMark text={oldValue} /> to <TextMark text={newValue} />
            </>
        )
    if (field === "archive") return newValue ? "archived this" : "restored this"
    if (!oldValue)
        return (
            <>
                set the {field} to <TextMark text={newValue} />
            </>
        )
    if (!newValue)
        return (
            <>
                removed the {field} <TextMark text={oldValue} />
            </>
        )
    return (
        <>
            changed the {field} from <TextMark text={oldValue} /> to <TextMark text={newValue} />
        </>
    )
}

/**
 * What one person changed, as the parts of one sentence in the order they came: "moved it from Backlog to Review,
 * added labels Auth and Bug, assigned Sam".
 */
export function changePhrases(entries: Entry[]): ReactNode[] {
    const steps = new Map<string, string[]>()
    const people = { assigned: [] as Named[], unassigned: [] as Named[] }
    const labels = { added: [] as Named[], removed: [] as Named[] }
    const order: (string | Entry)[] = []
    const place = (key: string) => !order.includes(key) && order.push(key)
    for (const one of entries) {
        if (isOneValue(one.field)) {
            const known = steps.get(one.field)
            if (known) known.push(one.newValue)
            else steps.set(one.field, [one.oldValue, one.newValue])
            place(one.field)
        } else if (one.field === "label") {
            const list = one.newValue ? labels.added : labels.removed
            const name = one.newValue || one.oldValue
            list.push({ mark: <LabelMark key={one.id} name={name} />, name })
            place(one.newValue ? "label added" : "label removed")
        } else if (one.field === "assignee" || one.field === "also assigned") {
            if (one.oldValue) {
                people.unassigned.push({
                    mark: <PersonMark key={"o" + one.id} id={one.oldPerson} name={one.oldValue} />,
                    name: one.oldValue,
                })
                place("unassigned")
            }
            if (one.newValue) {
                people.assigned.push({
                    mark: <PersonMark key={"n" + one.id} id={one.newPerson} name={one.newValue} />,
                    name: one.newValue,
                })
                place("assigned")
            }
        } else order.push(one)
    }
    return order.map((part) => {
        if (typeof part !== "string") return otherPhrase(part)
        if (part === "assigned") return <>assigned {someOf(people.assigned)}</>
        if (part === "unassigned") return <>unassigned {someOf(people.unassigned)}</>
        if (part === "label added")
            return (
                <>
                    added {labels.added.length > 1 ? "labels" : "label"} {someOf(labels.added)}
                </>
            )
        if (part === "label removed")
            return (
                <>
                    removed {labels.removed.length > 1 ? "labels" : "label"}{" "}
                    {someOf(labels.removed)}
                </>
            )
        return oneValuePhrase(part, steps.get(part)!)
    })
}
