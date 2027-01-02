import { Button } from "@kam/ui"
import { ChevronDown } from "@kam/ui/icons"
import type { ReactNode } from "react"

/** A part of the side column that folds to one row: its name, its count and a chevron. */
export function SideSection({
    id,
    title,
    count,
    open,
    toggle,
    extra,
    children,
}: {
    id: string
    title: string
    count: ReactNode
    open: boolean
    toggle: () => void
    /** Beside the header, such as Expand all. */
    extra?: ReactNode
    children: ReactNode
}) {
    const body = id + "-body"
    return (
        <section
            id={id}
            tabIndex={-1}
            aria-label={title}
            className="border-t border-line outline-none"
        >
            <div className="relative flex items-center">
                <button
                    type="button"
                    aria-expanded={open}
                    aria-controls={body}
                    onClick={toggle}
                    className="flex min-h-10 min-w-0 flex-1 items-center gap-2 px-4 text-left font-semibold text-ink focus-ring hover:bg-hover"
                >
                    <span className="truncate">{title}</span>
                    <span className="font-medium text-ink-faint tabular-nums">{count}</span>
                    <ChevronDown
                        size={16}
                        aria-hidden
                        className={
                            "ml-auto flex-none text-ink-faint transition-transform duration-120 motion-reduce:transition-none" +
                            (open ? "" : " -rotate-90")
                        }
                    />
                </button>
                {extra && (
                    <span className="absolute top-1/2 right-10 -translate-y-1/2">{extra}</span>
                )}
            </div>
            {open && (
                <div id={body} className="px-2 pt-2 pb-3">
                    {children}
                </div>
            )}
        </section>
    )
}

/** Opens every section at once, or folds them all again. */
export function FoldAll({
    expanded,
    expand,
    fold,
}: {
    expanded: boolean
    expand: () => void
    fold: () => void
}) {
    return (
        <Button variant="ghost" size="xs" onClick={expanded ? fold : expand}>
            {expanded ? "Fold all" : "Expand all"}
        </Button>
    )
}
