import type { Available } from "@kam/api"
import { Select, SelectContent, SelectItem, SelectTrigger, cn } from "@kam/ui"
import { Gauge } from "@kam/ui/icons"
import { aiModels } from "../../../../providers/registry"
import type { ChatModel } from "../../hooks/useChatModel"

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

const triggerClass =
    "h-7 max-w-48 gap-1.5 border-0 bg-transparent px-1.5 text-[13px] text-muted shadow-none"

function ProviderMark({ provider }: { provider: string }) {
    const Mark = aiModels.find((one) => one.id === provider)?.Icon
    return Mark ? <Mark size={14} /> : null
}

/** Bars that fill with how hard the model thinks; the default is a gauge. */
function EffortIcon({ level }: { level: string }) {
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
                    className={cn(bar < filled ? "fill-current" : "fill-current opacity-25")}
                />
            ))}
        </svg>
    )
}

/** The model and effort the next question goes to. */
export function ModelPicker({
    models,
    chosen,
    disabled,
}: {
    models: Available[]
    chosen: ChatModel
    disabled?: boolean
}) {
    const { choice, model } = chosen
    if (!models.length) return null
    const items = models.map((one) => ({ value: one.id, label: one.name || one.model }))
    const levels = model?.effortLevels ?? []
    const efforts = [
        { value: "", label: "Default effort" },
        ...levels.map((one) => ({ value: one, label: levelNames[one] ?? one })),
    ]
    const effort = efforts.find((one) => one.value === choice?.effort) ?? efforts[0]!
    return (
        <>
            <Select
                items={items}
                value={choice?.model ?? null}
                disabled={disabled}
                onValueChange={(next) => {
                    if (next == null) return
                    const to = models.find((one) => one.id === next)
                    const keep =
                        choice?.effort && to?.effortLevels?.includes(choice.effort as never)
                    chosen.pick({ model: String(next), effort: keep ? choice!.effort : "" })
                }}
            >
                <SelectTrigger aria-label="Model" size="sm" className={triggerClass}>
                    {model && <ProviderMark provider={model.provider} />}
                    <span className="truncate">
                        {model ? model.name || model.model : "Choose a model"}
                    </span>
                </SelectTrigger>
                <SelectContent>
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
            {choice && levels.length > 0 && (
                <Select
                    items={efforts}
                    value={choice.effort}
                    disabled={disabled}
                    onValueChange={(next) =>
                        chosen.pick({ model: choice.model, effort: String(next ?? "") })
                    }
                >
                    <SelectTrigger aria-label="Effort" size="sm" className={triggerClass}>
                        <EffortIcon level={effort.value} />
                        <span className="truncate">{effort.label}</span>
                    </SelectTrigger>
                    <SelectContent>
                        {efforts.map((one) => (
                            <SelectItem key={one.value} value={one.value}>
                                <span className="flex items-center gap-2">
                                    <EffortIcon level={one.value} />
                                    {one.label}
                                </span>
                            </SelectItem>
                        ))}
                    </SelectContent>
                </Select>
            )}
        </>
    )
}
