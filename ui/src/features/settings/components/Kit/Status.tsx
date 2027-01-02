import type { ReactNode } from "react"
import { Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { CircleAlert, CircleCheck, CircleDot, Clock } from "@kam/ui/icons"

export type Tone = "ok" | "off" | "failed" | "waiting" | "warn"

const looks = {
    ok: { Icon: CircleCheck, color: "text-ok" },
    off: { Icon: CircleDot, color: "text-ink-faint" },
    failed: { Icon: CircleAlert, color: "text-bad" },
    waiting: { Icon: Clock, color: "text-warn" },
    warn: { Icon: CircleAlert, color: "text-warn" },
}

// A state said in a word beside its icon, for a list where states must be told apart at a glance.
export function StatusWord({ tone, children }: { tone: Tone; children: ReactNode }) {
    const { Icon, color } = looks[tone]
    return (
        <span className={"inline-flex flex-none items-center gap-1.5 text-xs " + color}>
            <Icon size={14} aria-hidden />
            {children}
        </span>
    )
}

export function StatusIcon({
    tone,
    label,
    size = 16,
}: {
    tone: Tone
    label: string
    size?: number
}) {
    const { Icon, color } = looks[tone]
    return (
        <Tooltip>
            <TooltipTrigger
                render={<span role="img" aria-label={label} className={"inline-flex " + color} />}
            >
                <Icon size={size} aria-hidden />
            </TooltipTrigger>
            <TooltipContent>{label}</TooltipContent>
        </Tooltip>
    )
}

export function StatusLine({
    tone,
    title,
    label = "Status",
    children,
}: {
    tone: Tone
    title: ReactNode
    label?: string
    children?: ReactNode
}) {
    const { Icon, color } = looks[tone]
    return (
        <section
            aria-label={label}
            className="flex items-start gap-3 rounded-xl border border-line bg-panel p-4"
        >
            <Icon size={20} aria-hidden className={"mt-px shrink-0 " + color} />
            <div className="grid min-w-0 flex-1 gap-1">
                <p className="font-semibold">{title}</p>
                {children && <div className="grid gap-1 text-sm text-ink-faint">{children}</div>}
            </div>
        </section>
    )
}
