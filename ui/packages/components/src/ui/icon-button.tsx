import * as React from "react"
import { Button as ButtonPrimitive } from "@ui-sdk/react/button"
import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "../lib/utils"

import { Tooltip, TooltipContent, TooltipTrigger } from "./tooltip"

const iconButtonVariants = cva(
    "inline-grid shrink-0 place-items-center rounded-md border border-transparent focus-ring transition-[background-color,color] duration-120 ease-out disabled:pointer-events-none disabled:opacity-50 motion-reduce:transition-none pointer-coarse:min-h-ctl-lg pointer-coarse:min-w-ctl-lg [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
    {
        variants: {
            variant: {
                ghost: "text-ink-faint hover:bg-hover hover:text-ink aria-expanded:bg-hover aria-expanded:text-ink aria-pressed:bg-active aria-pressed:text-ink",
                secondary: "border-line-strong bg-panel text-ink-soft shadow-raised hover:bg-hover",
            },
            size: {
                xs: "size-6 rounded-sm [&_svg:not([class*='size-'])]:size-3.5",
                sm: "size-ctl-sm",
                md: "size-ctl",
            },
        },
        defaultVariants: { variant: "ghost", size: "sm" },
    },
)

/** A button that shows only an icon. Its label is its accessible name and its tooltip (R34), unless a shorter tip is given. */
function IconButton({
    className,
    variant,
    size,
    label,
    shortcut,
    tip = label,
    ...props
}: Omit<React.ComponentProps<typeof ButtonPrimitive>, "aria-label"> &
    VariantProps<typeof iconButtonVariants> & {
        label: string
        /** The keys shown beside the label in the tooltip. */
        shortcut?: React.ReactNode
        /** The tooltip, when the label says more than it needs to, such as whose comment it acts on. */
        tip?: React.ReactNode
    }) {
    return (
        <Tooltip>
            <TooltipTrigger
                render={
                    <ButtonPrimitive
                        data-slot="icon-button"
                        aria-label={label}
                        className={cn(iconButtonVariants({ variant, size }), className)}
                        {...props}
                    />
                }
            />
            <TooltipContent>
                {tip}
                {shortcut}
            </TooltipContent>
        </Tooltip>
    )
}

export { IconButton, iconButtonVariants }
