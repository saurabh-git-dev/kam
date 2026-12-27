import { useEffect, useLayoutEffect, useRef, useState } from "react"
import { Skeleton, Spinner } from "@kam/ui"

// Where the shape of what comes is not known. Pages that know it use the placeholders in LoadingPages.
export function LoadingRows({ label, className = "" }: { label: string; className?: string }) {
    return (
        <div role="status" aria-label={label} className={"flex justify-center py-6 " + className}>
            <Spinner aria-hidden className="size-5 text-muted-foreground" />
        </div>
    )
}

/** The whole window, while it is not known yet which page comes: the app or the sign-in. */
export function LoadingApp() {
    return (
        <main className="grid h-dvh place-items-center" role="status" aria-label="Loading">
            <Spinner aria-hidden className="size-6 text-muted-foreground" />
        </main>
    )
}

export function LoadingItems({ layout }: { layout: "board" | "list" | "table" }) {
    if (layout !== "board")
        return (
            <div role="status" aria-label="Loading work items">
                {[62, 48, 70, 40, 56, 66, 44, 58, 50].map((width) => (
                    <div
                        key={width}
                        className="flex items-center gap-3 border-b border-line px-4.5 py-2.5"
                    >
                        <Skeleton className="size-3.5 shrink-0 rounded-full" />
                        <Skeleton className="h-3 w-14 shrink-0" />
                        <Skeleton className="h-3.5" style={{ width: width + "%" }} />
                        <Skeleton className="ml-auto h-5 w-16 shrink-0" />
                        <Skeleton className="size-5 shrink-0 rounded-full" />
                    </div>
                ))}
            </div>
        )
    return (
        <div className="flex min-h-full gap-3 pb-6" role="status" aria-label="Loading work items">
            {[3, 4, 2, 3].map((cards, lane) => (
                <div className="min-w-51.5 flex-1 max-[721px]:min-w-[75vw]" key={lane}>
                    <div className="flex h-11 items-center gap-2 px-1">
                        <Skeleton className="size-3.5 rounded-full bg-foreground/10" />
                        <Skeleton className="h-4 w-24 bg-foreground/10" />
                        <Skeleton className="h-3 w-4 bg-foreground/10" />
                    </div>
                    <div className="grid gap-2">
                        {Array.from({ length: cards }, (_, i) => (
                            <div
                                key={i}
                                className="grid gap-2.5 rounded-[9px] border border-line bg-card p-3 shadow-[0_1px_2px_#00000007]"
                            >
                                <Skeleton className="h-3 w-16" />
                                <Skeleton className="h-4 w-11/12" />
                                <Skeleton className="h-4 w-1/2" />
                            </div>
                        ))}
                    </div>
                </div>
            ))}
        </div>
    )
}

export function useCopied() {
    const [copied, setCopied] = useState(0)
    useEffect(() => {
        if (!copied) return
        const timer = setTimeout(() => setCopied(0), 1500)
        return () => clearTimeout(timer)
    }, [copied])
    return [copied > 0, () => setCopied((n) => n + 1)] as const
}

// A short message beside the button it is placed in. The top layer keeps lists and panels from cutting it off.
function Tip({ text }: { text: string }) {
    const tip = useRef<HTMLSpanElement>(null)
    useLayoutEffect(() => {
        const el = tip.current!
        const button = el.closest("button")!.getBoundingClientRect()
        el.showPopover()
        const left = button.left + button.width / 2 - el.offsetWidth / 2
        el.style.left =
            Math.max(6, Math.min(left, document.documentElement.clientWidth - el.offsetWidth - 6)) +
            "px"
        const above = button.top - el.offsetHeight - 6
        el.style.top = (above > 6 ? above : button.bottom + 6) + "px"
    }, [])
    return (
        <span
            ref={tip}
            popover="manual"
            className="pointer-events-none fixed inset-auto m-0 rounded-md border-0 bg-foreground px-2 py-1 text-xs font-medium text-background"
        >
            {text}
        </span>
    )
}
export function Copied({ show, text = "Copied" }: { show: boolean; text?: string }) {
    // Out of the flow, because an empty one would still take a gap beside the icon.
    return (
        <span role="status" className="absolute">
            {show && <Tip text={text} />}
        </span>
    )
}
