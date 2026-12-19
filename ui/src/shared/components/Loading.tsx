import { useEffect, useLayoutEffect, useRef, useState } from "react"
import { Skeleton } from "@kam/ui"
import { AppMark } from "./AppMark"

// Placeholders take the shape of what is coming, so the page around them can stay and nothing jumps.
export function LoadingRows({
    label,
    rows = 4,
    className = "",
}: {
    label: string
    rows?: number
    className?: string
}) {
    return (
        <div role="status" aria-label={label} className={"grid gap-4 py-2 " + className}>
            {Array.from({ length: rows }, (_, i) => (
                <Skeleton
                    key={i}
                    className="h-4"
                    style={{ width: [92, 68, 80, 54][i % 4] + "%" }}
                />
            ))}
        </div>
    )
}

export function LoadingItems({ layout }: { layout: "board" | "list" | "table" }) {
    if (layout !== "board")
        return <LoadingRows label="Loading work items" rows={9} className="p-4" />
    return (
        <div className="flex min-h-full gap-3 pb-6" role="status" aria-label="Loading work items">
            {[3, 4, 2, 3].map((cards, lane) => (
                <div className="min-w-51.5 flex-1 max-[721px]:min-w-[75vw]" key={lane}>
                    <div className="flex h-11 items-center px-1">
                        <Skeleton className="h-4 w-24" />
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

export function LoadingWorkspace() {
    return (
        <main className="flex h-dvh" role="status" aria-label="Loading workspace">
            <div className="hidden w-56 content-start gap-4 border-r p-4 md:grid">
                <div className="flex items-center gap-2">
                    <AppMark size={28} />
                    <Skeleton className="h-4 w-20" />
                </div>
                <Skeleton className="mb-4 h-8" />
                {[60, 44, 52, 40].map((width) => (
                    <Skeleton key={width} className="h-4" style={{ width: width + "%" }} />
                ))}
            </div>
            <div className="grow">
                <div className="flex h-13 items-center border-b px-6">
                    <Skeleton className="h-4 w-40" />
                </div>
                <LoadingRows label="Loading page" rows={6} className="p-6" />
            </div>
        </main>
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
