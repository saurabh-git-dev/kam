import type { ReactNode } from "react"
import { cn } from "./lib/utils"

/**
 * A list beside the page, such as Pilot's chats or the sections of Settings. On a small screen it is drawn as the
 * sidebar is: a full-height panel over the page that `open` slides in, with the overlay behind it that closes it.
 */
export function SidePanel({
    label,
    open,
    close,
    closeLabel,
    className,
    children,
}: {
    label: string
    open: boolean
    close: () => void
    closeLabel: string
    className?: string
    children: ReactNode
}) {
    return (
        <>
            {open && (
                <button
                    type="button"
                    className="fixed inset-0 z-30 bg-(--k-overlay) md:hidden"
                    aria-label={closeLabel}
                    onClick={close}
                />
            )}
            <aside
                aria-label={label}
                data-open={open || undefined}
                className={cn(
                    "flex w-65 shrink-0 flex-col gap-2.5 border-r border-line bg-sub p-3 max-md:invisible max-md:fixed max-md:inset-y-0 max-md:left-0 max-md:z-40 max-md:w-[min(300px,86vw)] max-md:-translate-x-full max-md:shadow-float max-md:transition-[translate,visibility] max-md:duration-150 max-md:data-open:visible max-md:data-open:translate-x-0",
                    className,
                )}
            >
                {children}
            </aside>
        </>
    )
}

/** A link in a `SidePanel`, marked while its page is open. */
export const sidePanelLink =
    "flex h-ctl-sm w-full not-last:mb-px items-center gap-2 rounded-md px-2 text-sm font-medium text-ink-soft focus-ring transition-colors duration-120 ease-out hover:bg-hover aria-[current=page]:bg-active aria-[current=page]:text-ink motion-reduce:transition-none"

/** The scrolling list of a `SidePanel`: its slim scrollbar sits against the panel's edge, past the padding. */
export const sidePanelList = "-mr-3 min-h-0 grow overflow-y-auto pr-3 slim-scrollbar"
