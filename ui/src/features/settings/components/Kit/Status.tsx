import type { ReactNode } from "react"
import { Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { CircleAlert, CircleCheck, CircleDot, Clock } from "@kam/ui/icons"

// A state as an icon: in a row of a list, or as the one line at the top of a page.

/** connected and working, not set up or off, failed the last time, or waiting for something. */
export type Tone = "ok" | "off" | "failed" | "waiting"

const looks = {
    ok: { Icon: CircleCheck, color: "text-emerald-600 dark:text-emerald-400" },
    off: { Icon: CircleDot, color: "text-muted" },
    failed: { Icon: CircleAlert, color: "text-destructive" },
    waiting: { Icon: Clock, color: "text-amber-600 dark:text-amber-400" },
}

/** A state as an icon, with its words as a tooltip and for screen readers. */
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

/** What is true now as one line with its state, and a few short facts below. */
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
                {children && <div className="grid gap-1 text-sm text-muted">{children}</div>}
            </div>
        </section>
    )
}
