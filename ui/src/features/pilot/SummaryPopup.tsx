import type { ReactNode } from "react"
import { useRouter } from "@tanstack/react-router"
import {
    Button,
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

export function PilotMenu({
    about,
    what,
    item,
    summarize,
    children,
}: {
    about: string
    what: string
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

export const closing = (work: Work, close: () => void): Work => ({
    ...work,
    openItem: (id) => {
        close()
        work.openItem(id)
    },
})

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
    chat,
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
    /** The person's own chat that holds this summary, where they can go on from it. */
    chat?: string
    children: ReactNode
}) {
    const router = useRouter()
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
                <div className="grid min-h-0 grid-cols-[minmax(0,1fr)] content-start gap-5 overflow-x-hidden overflow-y-auto p-5">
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
                    <footer className="flex items-center gap-3 border-t px-5 py-2.5 text-xs text-muted">
                        <span className="grow">
                            Written by Pilot, {fullText(written)}. Check important details.
                        </span>
                        {chat && (
                            <Button
                                size="sm"
                                variant="outline"
                                onClick={() => {
                                    setOpen(false)
                                    router.history.push("/pilot?chat=" + chat)
                                }}
                            >
                                <MessageSquare />
                                Continue in chat
                            </Button>
                        )}
                    </footer>
                )}
            </DialogContent>
        </Dialog>
    )
}
