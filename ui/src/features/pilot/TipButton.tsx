import type { ComponentProps, ReactNode } from "react"
import { Button, Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"

/** A small button with only an icon. Its label is read out and shown on hover; `tip` says more where that helps. */
export function TipButton({
    label,
    tip = label,
    variant = "ghost",
    size = "icon-sm",
    children,
    ...props
}: Omit<ComponentProps<typeof Button>, "children"> & {
    label: string
    tip?: string
    children: ReactNode
}) {
    return (
        <Tooltip>
            <TooltipTrigger
                render={
                    <Button
                        type="button"
                        variant={variant}
                        size={size}
                        aria-label={label}
                        {...props}
                    />
                }
            >
                {children}
            </TooltipTrigger>
            <TooltipContent>{tip}</TooltipContent>
        </Tooltip>
    )
}
