import type * as React from "react"
import { mergeProps, renderElement, type RenderProp } from "@ui-sdk/react/primitive"
import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "../lib/utils"

// A count or a short state beside a name, such as the unread count in the sidebar. Labels use Chip, not Badge.
const badgeVariants = cva(
    "group/badge inline-flex h-4.5 w-fit min-w-4.5 shrink-0 items-center justify-center gap-1 overflow-hidden rounded-full border border-transparent px-1.5 text-xs leading-none font-semibold whitespace-nowrap tabular-nums focus-ring [&>svg]:pointer-events-none [&>svg]:size-3!",
    {
        variants: {
            variant: {
                default: "bg-primary-soft text-primary-text [a]:hover:brightness-95",
                secondary: "bg-hover text-ink-soft [a]:hover:bg-active",
                destructive: "bg-bad-soft text-bad",
                ok: "bg-ok-soft text-ok",
                warn: "bg-warn-soft text-warn",
                outline: "border-line text-ink-soft [a]:hover:bg-hover",
                ghost: "text-ink-faint hover:bg-hover",
                link: "text-primary-text underline-offset-4 hover:underline",
            },
        },
        defaultVariants: {
            variant: "default",
        },
    },
)

function Badge({
    className,
    variant = "default",
    render,
    ...props
}: React.ComponentProps<"span"> & { render?: RenderProp } & VariantProps<typeof badgeVariants>) {
    return renderElement(
        "span",
        mergeProps(
            { "data-slot": "badge", "data-variant": variant },
            {
                className: cn(badgeVariants({ variant }), className),
            },
            props,
        ),
        render,
    )
}

export { Badge, badgeVariants }
