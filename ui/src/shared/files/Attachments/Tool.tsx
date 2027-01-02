import type { ReactNode } from "react"
import { Tooltip, TooltipContent, TooltipTrigger, cn } from "@kam/ui"

export const toolLook = cn(
    "inline-flex size-6.75 flex-none items-center justify-center rounded-md text-ink-faint hover:bg-hover hover:text-primary-text aria-disabled:cursor-default aria-disabled:opacity-50 aria-disabled:hover:bg-transparent aria-pressed:bg-hover aria-pressed:text-primary-text [&_svg]:size-3.75",
)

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

export function DownloadTool({
    name,
    href,
    fileName,
    className,
    children,
}: {
    name: string
    href: string
    fileName: string
    className?: string
    children: ReactNode
}) {
    return (
        <Tooltip>
            <TooltipTrigger
                render={<a href={href} download={fileName} aria-label={name} />}
                className={cn(toolLook, className)}
            >
                {children}
            </TooltipTrigger>
            <TooltipContent>Download</TooltipContent>
        </Tooltip>
    )
}
