import type { ReactNode } from "react"

/** A value of the item that opens its picker, with no box until it is hovered. */
export const valueLook =
    "inline-flex min-h-7 max-w-full min-w-0 flex-wrap items-center gap-1.5 rounded-md px-1.5 py-0.5 text-left text-sm text-ink transition-colors duration-120 enabled:hover:bg-hover aria-expanded:bg-hover [&_svg]:flex-none"
export const none = <span className="text-ink-faint">None</span>

/** One line of the list: a muted icon and name on the left, the value on the right. */
export function Property({
    icon,
    name,
    children,
}: {
    icon: ReactNode
    name: string
    children: ReactNode
}) {
    return (
        <div className="flex min-h-8 items-center gap-2">
            <span className="flex w-24 flex-none items-center gap-1.5 self-start pt-1.5 text-sm text-ink-faint [&_svg]:size-3.5">
                {icon}
                <span className="truncate">{name}</span>
            </span>
            <div className="flex min-w-0 flex-1 flex-wrap items-center gap-1">{children}</div>
        </div>
    )
}
