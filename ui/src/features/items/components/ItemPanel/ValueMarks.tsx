import { LabelChip } from "@kam/ui"
import { PriorityIcon, WorkflowIcon } from "@kam/ui/workflow"
import { Faces, Name } from "../../../../shared/components/People"
import { priorityName } from "../../Priority"
import { usePanel } from "./context"

// A value inside a sentence of the feed: its icon and its name in the text's own size, with no box. Labels are the
// only pills.
const mark = "inline-flex h-6 max-w-full items-center gap-1 align-top font-medium text-ink-soft"

export function StatusMark({ name }: { name: string }) {
    const { states } = usePanel()
    const state = states.find((one) => one.name === name)
    return (
        <span className={mark}>
            <WorkflowIcon {...state} size={14} />
            <span className="truncate">{name || "None"}</span>
        </span>
    )
}

export function PriorityMark({ value }: { value: string }) {
    const name = priorityName(value || "none")
    return (
        <span className={mark}>
            <PriorityIcon value={value || "none"} size={14} label={name} />
            {name}
        </span>
    )
}

export function LabelMark({ name }: { name: string }) {
    const { labels } = usePanel()
    const label = labels.find((one) => one.name === name)
    return (
        <span className="inline-flex h-6 items-center align-top">
            <LabelChip label={{ name, color: label?.color ?? "var(--k-ink-faint)" }} />
        </span>
    )
}

export function PersonMark({ id, name }: { id?: string; name: string }) {
    return (
        <span className={mark}>
            <Faces people={[{ id, name }]} />
            <Name id={id} name={name} />
        </span>
    )
}

/** A plain value, such as a cycle, a date or a field's text. */
export function TextMark({ text }: { text: string }) {
    return <span className={mark}>{text}</span>
}
