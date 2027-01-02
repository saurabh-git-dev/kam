import * as React from "react"
import { Toggle as TogglePrimitive } from "@ui-sdk/react/toggle"
import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "../lib/utils"

const toggleVariants = cva(
    "group/toggle inline-flex items-center justify-center gap-1.5 rounded-md text-sm font-medium whitespace-nowrap text-ink-soft focus-ring transition-[background-color,color] duration-120 ease-out hover:bg-hover hover:text-ink disabled:pointer-events-none disabled:opacity-50 aria-invalid:border-bad aria-pressed:bg-active aria-pressed:text-ink motion-reduce:transition-none [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
    {
        variants: {
            variant: {
                default: "bg-transparent",
                // A choice among several, as in a dialog: the chosen one takes the accent.
                outline:
                    "border border-line-strong bg-panel aria-pressed:border-primary aria-pressed:bg-primary-soft aria-pressed:text-primary-text",
                // One part of a segmented control: the chosen one is raised on the grey track.
                segmented:
                    "text-ink-faint hover:bg-transparent aria-pressed:bg-chosen aria-pressed:text-ink aria-pressed:shadow-raised aria-pressed:ring-1 aria-pressed:ring-line-strong dark:aria-pressed:ring-0",
            },
            size: {
                default: "h-ctl min-w-ctl px-3",
                sm: "h-ctl-sm min-w-ctl-sm px-2.5 pointer-coarse:min-h-ctl-lg pointer-coarse:min-w-ctl-lg [&_svg:not([class*='size-'])]:size-3.5",
                lg: "h-ctl-lg min-w-ctl-lg px-3",
                // The parts of a segmented control, inside its track of the small control height; on a touch screen, of the
                // large one.
                xs: "h-6 min-w-6 rounded-sm px-2.5 pointer-coarse:min-h-ctl-lg pointer-coarse:min-w-ctl-lg",
            },
        },
        defaultVariants: {
            variant: "default",
            size: "default",
        },
    },
)

function Toggle({
    className,
    variant = "default",
    size = "default",
    ...props
}: React.ComponentProps<typeof TogglePrimitive> & VariantProps<typeof toggleVariants>) {
    return (
        <TogglePrimitive className={cn(toggleVariants({ variant, size, className }))} {...props} />
    )
}

export { Toggle, toggleVariants }
