import type { Available } from "@kam/api"
import { Select, SelectContent, SelectItem, SelectTrigger, cn } from "@kam/ui"
import { Gauge } from "@kam/ui/icons"
import { aiModels } from "../../providers/registry"

const levelNames: Record<string, string> = {
    none: "No thinking",
    minimal: "Minimal",
    low: "Low",
    medium: "Medium",
    high: "High",
    xhigh: "Extra high",
    max: "Max",
}
const order = Object.keys(levelNames)

/** What an effort level is called; the empty one is the model's own default. */
export const effortName = (level: string) =>
    level ? (levelNames[level] ?? level) : "Default effort"

const triggers = {
    /** Plain, for a row of tools such as the chat's composer. */
    bare: "h-7 max-w-48 gap-1.5 border-0 bg-transparent px-1.5 text-[13px] text-muted shadow-none",
    field: "max-w-64 gap-1.5",
}

export function ProviderMark({ provider }: { provider: string }) {
    const Mark = aiModels.find((one) => one.id === provider)?.Icon
    return Mark ? <Mark size={14} /> : null
}

/** Bars that fill with how hard the model thinks; the default is a gauge. */
export function EffortIcon({ level }: { level: string }) {
    if (!level) return <Gauge className="size-3.5 shrink-0" aria-hidden />
    const filled = Math.max(order.indexOf(level), 0)
    return (
        <svg viewBox="0 0 14 14" className="size-3.5 shrink-0" aria-hidden>
            {[0, 1, 2, 3, 4, 5].map((bar) => (
                <rect
                    key={bar}
                    x={bar * 2.3}
                    y={12 - (bar + 1) * 2}
                    width="1.6"
                    height={(bar + 1) * 2}
                    rx="0.5"
                    className={cn("fill-current", bar >= filled && "opacity-25")}
                />
            ))}
        </svg>
    )
}

type Common = {
    label: string
    value: string
    disabled?: boolean
    look?: keyof typeof triggers
    onChange: (value: string) => void
}

/** A model, with its provider's mark. */
export function ModelSelect({
    models,
    placeholder = "Choose a model",
    label,
    value,
    disabled,
    look = "field",
    onChange,
}: Common & { models: Available[]; placeholder?: string }) {
    const model = models.find((one) => one.id === value)
    return (
        <Select
            items={models.map((one) => ({ value: one.id, label: one.name || one.model }))}
            value={model ? value : null}
            disabled={disabled}
            onValueChange={(next) => next != null && onChange(String(next))}
        >
            <SelectTrigger aria-label={label} size="sm" className={triggers[look]}>
                <span className="flex min-w-0 flex-1 items-center gap-1.5">
                    {model && <ProviderMark provider={model.provider} />}
                    <span className={cn("truncate", !model && "text-muted")}>
                        {model ? model.name || model.model : placeholder}
                    </span>
                </span>
            </SelectTrigger>
            <SelectContent className="w-auto">
                {models.map((one) => (
                    <SelectItem key={one.id} value={one.id}>
                        <span className="flex items-center gap-2">
                            <ProviderMark provider={one.provider} />
                            {one.name || one.model}
                        </span>
                    </SelectItem>
                ))}
            </SelectContent>
        </Select>
    )
}

/** How hard a model thinks: its own levels, after its default. */
export function EffortSelect({
    levels,
    label,
    value,
    disabled,
    look = "field",
    onChange,
}: Common & { levels: string[] }) {
    const items = ["", ...levels].map((one) => ({ value: one, label: effortName(one) }))
    return (
        <Select
            items={items}
            value={value}
            disabled={disabled}
            onValueChange={(next) => onChange(String(next ?? ""))}
        >
            <SelectTrigger aria-label={label} size="sm" className={triggers[look]}>
                <span className="flex min-w-0 flex-1 items-center gap-1.5">
                    <EffortIcon level={value} />
                    <span className="truncate">{effortName(value)}</span>
                </span>
            </SelectTrigger>
            <SelectContent className="w-auto">
                {items.map((one) => (
                    <SelectItem key={one.value} value={one.value}>
                        <span className="flex items-center gap-2">
                            <EffortIcon level={one.value} />
                            {one.label}
                        </span>
                    </SelectItem>
                ))}
            </SelectContent>
        </Select>
    )
}
