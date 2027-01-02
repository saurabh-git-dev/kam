import type * as React from "react"
import { mergeProps, renderElement, type RenderProp } from "@ui-sdk/react/primitive"
import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "../lib/utils"

// One size for the same thing everywhere (R18): 22 tall, 13 text, 14 icon. Labels are the only pills (R19).
const chipVariants = cva(
    "inline-flex h-5.5 max-w-full shrink-0 items-center gap-1 rounded-md border text-sm leading-none font-medium whitespace-nowrap text-ink focus-ring transition-[background-color,border-color] duration-120 ease-out motion-reduce:transition-none [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-3.5 [button]:hover:bg-hover",
    {
        variants: {
            variant: {
                default: "border-line bg-panel px-1.5",
                on: "border-transparent bg-primary-soft px-1.5 text-primary-text",
                dashed: "border-dashed border-line-strong px-1.5 text-ink-faint",
                ghost: "border-transparent px-1.5",
                meta: "gap-1 border-transparent px-0.5 font-normal text-ink-faint",
                label: "gap-1.5 rounded-full border-line bg-panel pr-2 pl-1.5",
            },
        },
        defaultVariants: { variant: "default" },
    },
)

function Chip({
    className,
    variant = "default",
    render,
    ...props
}: React.ComponentProps<"span"> & { render?: RenderProp } & VariantProps<typeof chipVariants>) {
    return renderElement(
        "span",
        mergeProps(
            { "data-slot": "chip", "data-variant": variant },
            { className: cn(chipVariants({ variant }), className) },
            props,
        ),
        render,
    )
}

export { Chip, chipVariants }
