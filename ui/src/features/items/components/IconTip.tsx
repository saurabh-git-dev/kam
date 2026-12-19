import { Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import type { ReactNode } from "react"

/** A short thing said as an icon: its words are the tooltip and what a screen reader reads. */
export function IconTip({
    label,
    className,
    children,
}: {
    label: string
    className?: string
    children: ReactNode
}) {
    return (
        <Tooltip delay={250}>
            <TooltipTrigger
                render={<span role="img" aria-label={label} />}
                className={className ?? "inline-flex shrink-0 items-center"}
            >
                {children}
            </TooltipTrigger>
            <TooltipContent>{label}</TooltipContent>
        </Tooltip>
    )
}
