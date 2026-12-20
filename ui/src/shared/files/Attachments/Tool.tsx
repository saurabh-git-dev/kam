import type { ReactNode } from "react"
import { Tooltip, TooltipContent, TooltipTrigger, cn } from "@kam/ui"

// A small square button with only an icon, as in the file list and the preview.
export const toolLook = cn(
    "inline-flex size-6.75 flex-none items-center justify-center rounded-md text-muted-foreground hover:bg-muted hover:text-(--link) aria-disabled:cursor-default aria-disabled:opacity-50 aria-disabled:hover:bg-transparent aria-pressed:bg-muted aria-pressed:text-(--link) [&_svg]:size-3.75",
)

/** An icon that does something, named by its tooltip and its label. */
export function Tool({
    name,
    tip = name,
    children,
    onClick,
    disabled = false,
    active,
}: {
    name: string
    tip?: string
    children: ReactNode
    onClick: () => void
    disabled?: boolean
    /** Whether it is on, for a button that turns something on and off. */
    active?: boolean
}) {
    return (
        <Tooltip>
            <TooltipTrigger
                render={<button type="button" aria-label={name} />}
                className={toolLook}
                // A disabled button can't be reached, so its tooltip would never show: it only ignores presses.
                aria-disabled={disabled || undefined}
                aria-pressed={active}
                onClick={disabled ? undefined : onClick}
            >
                {children}
            </TooltipTrigger>
            <TooltipContent>{tip}</TooltipContent>
        </Tooltip>
    )
}

/** Downloads a file, as an icon with a tooltip. */
export function DownloadTool({
    name,
    href,
    fileName,
    children,
}: {
    name: string
    href: string
    fileName: string
    children: ReactNode
}) {
    return (
        <Tooltip>
            <TooltipTrigger
                render={<a href={href} download={fileName} aria-label={name} />}
                className={toolLook}
            >
                {children}
            </TooltipTrigger>
            <TooltipContent>Download</TooltipContent>
        </Tooltip>
    )
}
