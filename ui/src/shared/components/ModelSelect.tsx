import { cn } from "@kam/ui"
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
