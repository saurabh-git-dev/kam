import type { ComponentProps, ReactNode } from "react"
import { Button, Tooltip, TooltipContent, TooltipTrigger, cn } from "@kam/ui"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingRows } from "../../../../shared/components/Loading"

// The one look of the lists in the settings: a framed list of rows, each with its name, a line about it, short notes
// beside it, and its actions as icons.

/** A framed list. Its rows are Row or RowButton, or switches. */
export function List({
    label,
    className = "",
    children,
}: {
    label?: string
    className?: string
    children: ReactNode
}) {
    return (
        <ul
            aria-label={label}
            data-slot="list"
            className={
                "divide-y overflow-hidden rounded-xl border bg-panel [&>li]:min-w-0 " + className
            }
        >
            {children}
        </ul>
    )
}

/** A framed group of switches, with the look of a list. */
export function Switches({
    className = "",
    children,
}: {
    className?: string
    children: ReactNode
}) {
    return (
        <div
            data-slot="list"
            className={"divide-y overflow-hidden rounded-xl border bg-panel " + className}
        >
            {children}
        </div>
    )
}

const row = cn(
    "flex w-full min-w-0 items-center gap-x-3.5 gap-y-1 px-4 py-2.75 text-left max-md:flex-wrap",
)

/** A row that only shows, with its actions at the end. */
export function Row({ className = "", children }: { className?: string; children: ReactNode }) {
    return <li className={row + " " + className}>{children}</li>
}

/** A row that opens what it shows. */
export function RowButton({
    onClick,
    dim,
    children,
}: {
    onClick: () => void
    /** Shown fainter, such as someone who was deactivated. */
    dim?: boolean
    children: ReactNode
}) {
    return (
        <li>
            <button
                type="button"
                onClick={onClick}
                className={row + " hover:bg-soft " + (dim ? "opacity-70" : "")}
            >
                {children}
            </button>
        </li>
    )
}

/** The name of a row and a line about it. On a phone it takes the first line. */
export function RowText({
    title,
    about,
    className = "",
}: {
    title: ReactNode
    about?: ReactNode
    className?: string
}) {
    return (
        <span className={"min-w-0 flex-1 max-md:basis-[calc(100%-2rem)] " + className}>
            <strong className="block font-medium">{title}</strong>
            {about && <small className="block truncate text-xs text-muted">{about}</small>}
        </span>
    )
}

/** A short note beside a row, such as when it was last used. */
export function Aside({ className = "", children }: { className?: string; children: ReactNode }) {
    return (
        <small className={"max-w-52 flex-none truncate text-xs text-muted " + className}>
            {children}
        </small>
    )
}

/** What an empty list says, with what to do next. */
function EmptyNote({ children }: { children: ReactNode }) {
    return (
        <div className="grid justify-items-center gap-3 rounded-xl border border-dashed px-4 py-10 text-center text-muted">
            {children}
        </div>
    )
}

/** Shows a list once it is loaded: loading rows first, then the error with a way to try again, or the empty text. */
export function Listed<T>({
    list,
    empty,
    children,
}: {
    list: { data?: T; isPending: boolean; error: Error | null; refetch: () => unknown }
    empty?: string | false
    children: (data: T) => ReactNode
}) {
    if (list.isPending) return <LoadingRows label="Loading" />
    if (list.data === undefined)
        return (
            <div className="flex flex-wrap items-center gap-2">
                <ErrorText error={list.error} className="p-0" />
                <Button variant="link" className="h-auto p-0" onClick={() => list.refetch()}>
                    Try again
                </Button>
            </div>
        )
    return empty ? (
        <EmptyNote>
            <p>{empty}</p>
        </EmptyNote>
    ) : (
        children(list.data)
    )
}

/** A short action as an icon, with its name as a tooltip and for screen readers. */
export function IconAction({
    label,
    children,
    danger,
    ...props
}: Omit<ComponentProps<typeof Button>, "aria-label" | "children"> & {
    label: string
    danger?: boolean
    children: ReactNode
}) {
    return (
        <Tooltip>
            <TooltipTrigger
                render={
                    <Button
                        type="button"
                        variant={danger ? "destructive" : "ghost"}
                        size="icon-sm"
                        aria-label={label}
                        {...props}
                    />
                }
            >
                {children}
            </TooltipTrigger>
            <TooltipContent>{label}</TooltipContent>
        </Tooltip>
    )
}
