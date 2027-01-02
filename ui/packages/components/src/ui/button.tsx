import * as React from "react"
import { Button as ButtonPrimitive } from "@ui-sdk/react/button"
import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "../lib/utils"

// primary, secondary, ghost and danger are kam's looks. default, outline and destructive are their older names, kept
// while the screens move over: default is primary, outline is secondary, destructive is a soft danger.
const primary = "bg-primary text-primary-ink hover:brightness-110"
const secondary =
    "border-line-strong bg-panel text-ink shadow-raised hover:bg-hover aria-expanded:bg-hover"

const buttonStyles = cva(
    "group/button inline-flex shrink-0 items-center justify-center rounded-md border border-transparent text-sm font-medium whitespace-nowrap focus-ring transition-[background-color,border-color,color,filter] duration-120 ease-out select-none disabled:pointer-events-none disabled:opacity-50 aria-invalid:border-bad motion-reduce:transition-none [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
    {
        variants: {
            variant: {
                primary,
                default: primary,
                secondary,
                outline: secondary,
                ghost: "text-ink-soft hover:bg-hover hover:text-ink aria-expanded:bg-hover aria-expanded:text-ink",
                danger: "bg-bad text-bg hover:brightness-110",
                destructive: "bg-bad-soft text-bad hover:bg-bad hover:text-bg",
                link: "text-primary-text underline-offset-4 hover:underline",
            },
            size: {
                md: "h-ctl gap-1.5 px-3",
                default: "h-ctl gap-1.5 px-3",
                xs: "h-6 gap-1 rounded-sm px-2 text-xs [&_svg:not([class*='size-'])]:size-3.5",
                sm: "h-ctl-sm gap-1 px-2.5 [&_svg:not([class*='size-'])]:size-3.5",
                lg: "h-ctl-lg gap-2 px-4",
                icon: "size-ctl",
                "icon-xs": "size-6 rounded-sm [&_svg:not([class*='size-'])]:size-3.5",
                "icon-sm": "size-ctl-sm",
                "icon-lg": "size-ctl-lg",
            },
        },
        defaultVariants: {
            variant: "default",
            size: "default",
        },
    },
)

/** A button's classes, merged so a variant's border or colour wins over the base's, also on a link or a label. */
const buttonVariants = (...props: Parameters<typeof buttonStyles>) => cn(buttonStyles(...props))

function Button({
    className,
    variant = "default",
    size = "default",
    ...props
}: React.ComponentProps<typeof ButtonPrimitive> & VariantProps<typeof buttonVariants>) {
    return (
        <ButtonPrimitive
            data-slot="button"
            data-variant={variant}
            data-size={size}
            className={buttonVariants({ variant, size, className })}
            {...props}
        />
    )
}

export { Button, buttonVariants }
