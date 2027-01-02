import { ArrowRight, CirclePlus, UserRoundPlus, UserRoundMinus, Tag } from "@kam/ui/icons"
import { Chip, chipLook } from "./Chip"
import { Priority } from "./Priority"
import type { State } from "./boardDisplay"
import { dayOnly, dayText } from "../../shared/lib/dates"
import { Markdown } from "../../shared/editor/Markdown"
import { Name } from "../../shared/components/People"

type Change = {
    states?: State[]
    labels?: State[]
    field: string
    oldValue: string
    newValue: string
    oldPerson?: string
    newPerson?: string
    pilot?: boolean
}

const words: Record<string, string> = {
    state: "status",
    type: "type",
    priority: "priority",
    title: "title",
    module: "module",
    cycle: "cycle",
    label: "label",
    "start date": "start date",
    "due date": "due date",
}
const capitalized = new Set(["priority", "type"])
const day = (value: string) => {
    const date = new Date(value.replace(" ", "T").replace(/([+-]\d\d)$/, "$1:00"))
    return Number.isNaN(date.getTime()) ? value : dayOnly(date)
}

const codeKinds: Record<string, string> = {
    pull_request: "pull request",
    issue: "issue",
    branch: "branch",
    commit: "commit",
}

/** A link to code that this person may not open: what happened, and its kind only. */
function codeChange(change: string, kind: string) {
    const what = codeKinds[kind] ?? "code"
    if (change === "completed") return "Completed by a merged " + what
    return (
        (change === "unlinked" ? "Unlinked " : "Linked ") + (what === "issue" ? "an " : "a ") + what
    )
}

// One line for what changed. The server already turned stored IDs into names.
export function ActivityChange({
    field,
    oldValue,
    newValue,
    states,
    labels,
    oldPerson,
    newPerson,
    pilot,
}: Change) {
    if (field === "comment") return <Markdown text={newValue} pilot={pilot} />
    if (field === "created")
        return (
            <span className={chipLook}>
                <CirclePlus size={12} className="text-emerald-500" />
                Created
            </span>
        )
    if (field === "description")
        return <p>{newValue ? "Updated the description" : "Removed the description"}</p>
    if (field === "comment deleted") return <p>Deleted a comment</p>
    if (field === "comment restored") return <p>Restored a comment</p>
    if (field === "code") return <p>{codeChange(newValue, oldValue)}</p>
    if (field === "triage snooze" || field === "snooze")
        return (
            <p>
                {newValue ? (
                    <>
                        Snoozed until <strong>{day(newValue)}</strong>
                    </>
                ) : (
                    "Ended the snooze"
                )}
            </p>
        )
    if (field === "label")
        return (
            <p>
                {newValue ? "Added" : "Removed"}{" "}
                <Chip
                    entry={
                        labels?.find((l) => l.name === (newValue || oldValue)) ?? {
                            name: newValue || oldValue,
                            icon: "tag",
                        }
                    }
                />
            </p>
        )
    if (field.startsWith("field:"))
        return (
            <p className="flex flex-wrap items-center gap-2">
                <span className="text-ink-faint">{field.slice(6)}</span>
                <span className="wrap-break-word">{oldValue || "Empty"}</span>
                <ArrowRight size={12} />
                <strong className="wrap-break-word">{newValue || "Empty"}</strong>
            </p>
        )
    if (field === "blocked")
        return <p>{newValue === "blocked" ? "Blocked by other work" : "No longer blocked"}</p>
    if (field === "reminder")
        return (
            <p>
                {newValue === "overdue"
                    ? "Reminded the people assigned that this is overdue"
                    : "Reminded the people assigned that this is due soon"}{" "}
                <span className="text-ink-faint">({oldValue})</span>
            </p>
        )
    if (field === "merge") return <p>Merged, but other work still blocks this item</p>
    if (field === "moved")
        return (
            <p>
                Moved from {oldValue} to {newValue}
            </p>
        )
    if (field === "archive")
        return <p>{newValue ? "Archived this work item" : "Restored this work item"}</p>
    if (field === "assignee" || field === "also assigned")
        return (
            <p className="flex flex-wrap items-center gap-2">
                {oldValue && (
                    <span className="inline-flex items-center gap-2">
                        Unassigned{" "}
                        <span className={chipLook}>
                            <UserRoundMinus size={13} className="text-red-500" />
                            <Name id={oldPerson} name={oldValue} />
                        </span>
                    </span>
                )}
                {newValue && (
                    <span className="inline-flex items-center gap-2">
                        Assigned{" "}
                        <span className={chipLook}>
                            <UserRoundPlus size={13} className="text-emerald-500" />
                            <Name id={newPerson} name={newValue} />
                        </span>
                    </span>
                )}
            </p>
        )
    const none = field === "priority" ? "none" : ""
    const name = (value: string) =>
        field.endsWith(" date") && value
            ? dayText(value)
            : capitalized.has(field)
              ? value.charAt(0).toUpperCase() + value.slice(1)
              : value
    const word = words[field] ?? field
    if (
        ["state", "priority", "due date", "start date", "type", "cycle", "module"].includes(field)
    ) {
        const badge = (v: string) =>
            field === "state" ? (
                <Chip entry={states?.find((s) => s.name === v) ?? { name: v || "None" }} />
            ) : (
                <span className={chipLook}>
                    {field === "priority" ? (
                        <Priority value={v || "none"} />
                    ) : (
                        <>
                            <Tag size={12} />
                            {name(v) || "None"}
                        </>
                    )}
                </span>
            )
        return (
            <p className="flex flex-wrap items-center gap-2">
                <span className="text-ink-faint capitalize">{word}</span>
                {badge(oldValue)}
                <ArrowRight size={12} />
                {badge(newValue)}
            </p>
        )
    }
    if (newValue === none)
        return (
            <p>
                Removed the {word} <span className="text-ink-faint">{name(oldValue)}</span>
            </p>
        )
    if (oldValue === none)
        return (
            <p>
                Set the {word} to <strong>{name(newValue)}</strong>
            </p>
        )
    return (
        <p>
            Changed the {word} from <span className="text-ink-faint">{name(oldValue)}</span> to{" "}
            <strong>{name(newValue)}</strong>
        </p>
    )
}
