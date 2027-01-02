import { Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import type { ReactElement, ReactNode } from "react"
import { KeyCaps } from "./KeyCaps"

/** A button with its tooltip: the label, and the keys when it has a shortcut. */
export function ButtonTip({
    label,
    keys,
    side,
    button,
    children,
}: {
    label: string
    keys?: string
    side?: "top" | "right"
    button: ReactElement
    children: ReactNode
}) {
    return (
        <Tooltip delay={250}>
            <TooltipTrigger render={button}>{children}</TooltipTrigger>
            <TooltipContent side={side}>
                {label}
                {keys && <KeyCaps keys={keys} />}
            </TooltipContent>
        </Tooltip>
    )
}
