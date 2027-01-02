import { PriorityIcon } from "@kam/ui/workflow"

export const priorityName = (value: string) =>
    value === "none" ? "No priority" : value[0].toUpperCase() + value.slice(1)

export function Priority({ value, compact = false }: { value: string; compact?: boolean }) {
    const name = priorityName(value)
    return (
        <span className="inline-flex items-center gap-1.5" title={name}>
            <PriorityIcon value={value} size={13} label={name} />
            {!compact && name}
        </span>
    )
}

/** A priority as a choice in a picker. */
export function priorityOption(value: string, selected: boolean) {
    const name = priorityName(value)
    return {
        id: value,
        text: name,
        selected,
        icon: <PriorityIcon value={value} size={13} />,
    }
}
