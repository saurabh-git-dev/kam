import type { ReactNode } from "react"
import { useRouter } from "@tanstack/react-router"
import {
    Dialog,
    DialogContent,
    DialogTitle,
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    Skeleton,
    Spinner,
} from "@kam/ui"
import { Bug, FileText, ListChecks, MessageSquare, RefreshCw, Sparkles } from "@kam/ui/icons"
import { fullText } from "../../shared/lib/dates"
import type { Work } from "./SummaryParts"
import { TipButton } from "./TipButton"

/** Pilot's menu for a work item or project: summarize it, ask about it, and for an item find a cause or plan. */
export function PilotMenu({
    about,
    what,
    item,
    summarize,
    children,
}: {
    about: string
    what: string
    /** Causes and plans are for one work item. */
    item?: boolean
    summarize: () => void
    children: ReactNode
}) {
    const router = useRouter()
    const go = (to: string) => router.history.push("/pilot?" + to + about)
    return (
        <DropdownMenu>
            {children}
            <DropdownMenuContent className="z-70 w-52" align="end">
                <DropdownMenuItem onClick={summarize}>
                    <FileText />
                    Summarize
                </DropdownMenuItem>
                <DropdownMenuItem onClick={() => go("")}>
                    <MessageSquare />
                    Ask about this {what}
                </DropdownMenuItem>
                {item && (
                    <>
                        <DropdownMenuItem onClick={() => go("research=cause&")}>
                            <Bug />
                            Find the cause
                        </DropdownMenuItem>
                        <DropdownMenuItem onClick={() => go("research=plan&")}>
                            <ListChecks />
                            Make a plan
                        </DropdownMenuItem>
                    </>
                )}
            </DropdownMenuContent>
        </DropdownMenu>
    )
}

/** Opening a work item from a summary closes the summary. */
export const closing = (work: Work, close: () => void): Work => ({
    ...work,
    openItem: (id) => {
        close()
        work.openItem(id)
    },
})

/** The window with a summary: what Pilot is doing, what went wrong, and what it wrote. */
export function SummaryPopup({
    title,
    subject,
    open,
    setOpen,
    busy,
    again,
    error,
    retry,
    before,
    written,
    children,
}: {
    title: string
    subject?: string
    open: boolean
    setOpen: (open: boolean) => void
    busy: string | false
    again: () => void
    error: Error | null
    retry: () => void
    before?: ReactNode
    written?: string
    children: ReactNode
}) {
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogContent
                className="z-100 flex max-h-[85dvh] flex-col gap-0 p-0 sm:max-w-3xl"
                overlayClassName="z-90"
            >
                <header className="flex min-h-13 items-center gap-2 border-b py-2 pr-12 pl-5">
                    <Sparkles size={16} className="shrink-0 text-accent" aria-hidden />
                    <DialogTitle className="shrink-0 text-sm font-semibold">{title}</DialogTitle>
                    <span className="min-w-0 grow truncate text-muted">{subject}</span>
                    {written && !busy && (
                        <TipButton label="Write again" onClick={again}>
                            <RefreshCw />
                        </TipButton>
                    )}
                </header>
                <div className="grid min-h-0 content-start gap-5 overflow-y-auto p-5">
                    {before}
                    <div aria-live="polite" className="grid min-w-0 gap-5">
                        {busy && (
                            <p role="status" className="flex items-center gap-2 text-muted">
                                <Spinner className="size-3.5" aria-hidden />
                                {busy}
                            </p>
                        )}
                        {busy && !written && (
                            <div className="grid gap-3" aria-hidden>
                                <Skeleton className="h-4 w-11/12" />
                                <Skeleton className="h-4 w-2/3" />
                                <Skeleton className="h-16 w-full" />
                            </div>
                        )}
                        {error && (
                            <p role="alert">
                                {error.message}{" "}
                                <button type="button" className="underline" onClick={retry}>
                                    Try again
                                </button>
                            </p>
                        )}
                        {written && <div className={busy ? "opacity-60" : ""}>{children}</div>}
                    </div>
                </div>
                {written && !busy && (
                    <footer className="border-t px-5 py-2.5 text-xs text-muted">
                        Written by Pilot, {fullText(written)}. Check important details.
                    </footer>
                )}
            </DialogContent>
        </Dialog>
    )
}
