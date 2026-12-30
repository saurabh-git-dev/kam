import { PriorityIcon } from "@kam/ui/workflow"

export function Priority({ value, compact = false }: { value: string; compact?: boolean }) {
    const name = value === "none" ? "No priority" : value[0].toUpperCase() + value.slice(1)
    return (
        <span className="inline-flex items-center gap-1.5" title={name}>
            <PriorityIcon value={value} size={13} label={name} />
            {!compact && name}
        </span>
    )
}
