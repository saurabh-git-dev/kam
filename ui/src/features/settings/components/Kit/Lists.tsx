import type { ComponentProps, ReactNode } from "react"
import { Button, Tooltip, TooltipContent, TooltipTrigger, cn } from "@kam/ui"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingRows } from "../../../../shared/components/Loading"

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

export function Row({ className = "", children }: { className?: string; children: ReactNode }) {
    return <li className={row + " " + className}>{children}</li>
}

export function RowButton({
    onClick,
    dim,
    children,
}: {
    onClick: () => void
    dim?: boolean
    children: ReactNode
}) {
    return (
        <li>
            <button
                type="button"
                onClick={onClick}
                className={row + " hover:bg-hover " + (dim ? "opacity-70" : "")}
            >
                {children}
            </button>
        </li>
    )
}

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
            {about && <small className="block truncate text-xs text-ink-faint">{about}</small>}
        </span>
    )
}

export function Aside({ className = "", children }: { className?: string; children: ReactNode }) {
    return (
        <small className={"max-w-52 flex-none truncate text-xs text-ink-faint " + className}>
            {children}
        </small>
    )
}

/** The one empty state of a settings list: what is missing, and what to do about it. */
export function EmptyNote({ children }: { children: ReactNode }) {
    return (
        <div className="grid justify-items-center gap-3 rounded-xl border border-dashed px-4 py-10 text-center text-ink-faint">
            {children}
        </div>
    )
}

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
                        variant={danger ? "ghost-danger" : "ghost"}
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
