import * as React from "react"
import { cn } from "../lib/utils"
import { useBodyScroll } from "./dialog-frame"

export type DialogSectionItem = { id: string; label: string; icon?: React.ReactNode }

/**
 * The body of an edit dialog with several parts, in place of DialogBody: the sections in a column on the left, like
 * the settings sidebar, and the chosen one on the right, which alone scrolls. It keeps one height, so switching
 * sections does not move the dialog: a flex basis, since flex-1's basis of 0 would let the content set it. It only
 * shrinks when the window is shorter. On a phone the sections sit in a row above. Only the chosen section scrolls.
 */
function DialogSections({
    label,
    sections,
    value,
    onValueChange,
    children,
    className,
}: {
    label: string
    sections: readonly DialogSectionItem[]
    value: string
    onValueChange: (id: string) => void
    children: React.ReactNode
    className?: string
}) {
    const scroll = useBodyScroll()
    return (
        <div
            data-slot="dialog-body"
            className={cn(
                "flex min-h-0 flex-1 flex-col border-t border-line sm:grow-0 sm:basis-md sm:flex-row",
                className,
            )}
        >
            <nav
                aria-label={label}
                className="slim-scrollbar flex shrink-0 gap-1 overflow-x-auto border-b border-line p-3 sm:w-45 sm:flex-col sm:overflow-x-visible sm:border-r sm:border-b-0"
            >
                {sections.map((one) => (
                    <button
                        type="button"
                        key={one.id}
                        aria-current={value === one.id ? "page" : undefined}
                        onClick={() => onValueChange(one.id)}
                        className="flex h-ctl shrink-0 items-center gap-2 rounded-md px-2.5 text-left text-sm font-medium text-ink-soft focus-ring transition-colors duration-120 ease-out hover:bg-hover hover:text-ink aria-[current=page]:bg-active aria-[current=page]:text-ink motion-reduce:transition-none [&_svg]:size-4 [&_svg]:shrink-0"
                    >
                        {one.icon}
                        <span className="truncate">{one.label}</span>
                    </button>
                ))}
            </nav>
            <div
                ref={scroll}
                className="slim-scrollbar min-h-0 min-w-0 flex-1 overflow-y-auto overscroll-contain px-5 pt-4 pb-5"
            >
                {children}
            </div>
        </div>
    )
}

/** One section of DialogSections: a small heading, a line about it and an optional action beside them, then its fields. */
function DialogSection({
    title,
    description,
    action,
    children,
    className,
    ...props
}: Omit<React.ComponentProps<"section">, "title"> & {
    title: string
    description?: React.ReactNode
    action?: React.ReactNode
}) {
    return (
        <section aria-label={title} className={cn("grid gap-4", className)} {...props}>
            <header className="flex items-start gap-3">
                <div className="min-w-0 flex-1">
                    <h3 className="font-heading text-md font-semibold text-ink">{title}</h3>
                    {description && <p className="mt-0.5 text-sm text-ink-faint">{description}</p>}
                </div>
                {action}
            </header>
            {children}
        </section>
    )
}

/** What removes or ends something, at the bottom of a dialog's last section and apart from its fields. */
function DangerZone({
    title = "Danger zone",
    children,
    className,
}: {
    title?: string
    children: React.ReactNode
    className?: string
}) {
    return (
        <div
            data-slot="danger-zone"
            className={cn("mt-2 grid gap-3 rounded-lg border border-bad/40 p-4", className)}
        >
            <h4 className="text-sm font-semibold text-bad">{title}</h4>
            {children}
        </div>
    )
}

export { DangerZone, DialogSection, DialogSections }
