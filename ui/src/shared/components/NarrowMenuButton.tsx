import type { ReactNode } from "react"
import { ChevronDown } from "@kam/ui/icons"

export function NarrowMenuButton({
    label,
    open,
    controls,
    toggle,
    className = "",
    children,
}: {
    label: string
    open: boolean
    controls: string
    toggle: () => void
    className?: string
    children: ReactNode
}) {
    return (
        <button
            type="button"
            aria-label={label}
            aria-expanded={open}
            aria-controls={controls}
            onClick={toggle}
            className={
                "flex min-h-10 w-full shrink-0 items-center gap-2 rounded-md border bg-panel px-3 text-left text-sm font-medium " +
                className
            }
        >
            {children}
            <ChevronDown
                size={16}
                className={
                    "ml-auto text-ink-faint transition-transform " + (open ? "rotate-180" : "")
                }
            />
        </button>
    )
}
