import type { ReactNode } from "react"
import { useRouter } from "@tanstack/react-router"
import {
    Button,
    Dialog,
    DialogBody,
    DialogContent,
    DialogFooter,
    DialogHeader,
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
import { chatAddress } from "../../shared/lib/chatAddress"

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
                        <DropdownMenuItem onClick={() => go("start=cause&")}>
                            <Bug />
                            Find the cause
                        </DropdownMenuItem>
                        <DropdownMenuItem onClick={() => go("start=plan&")}>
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
            <DialogContent size="lg" className="z-100" overlayClassName="z-90">
                <DialogHeader className="flex-row items-center gap-2">
                    <Sparkles size={16} className="shrink-0 text-primary-text" aria-hidden />
                    <DialogTitle className="shrink-0">{title}</DialogTitle>
                    <span className="min-w-0 grow truncate text-ink-faint">{subject}</span>
                    {written && !busy && (
                        <TipButton label="Write again" onClick={again}>
                            <RefreshCw />
                        </TipButton>
                    )}
                </DialogHeader>
                <DialogBody className="gap-5 overflow-x-hidden">
                    {before}
                    <div aria-live="polite" className="grid min-w-0 gap-5">
                        {busy && (
                            <p role="status" className="flex items-center gap-2 text-ink-faint">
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
                </DialogBody>
                {written && !busy && (
                    <DialogFooter className="flex-row items-center gap-3 text-xs text-ink-faint">
                        <span className="grow">
                            Written by Pilot, {fullText(written)}. Check important details.
                        </span>
                        {chat && (
                            <Button
                                variant="secondary"
                                onClick={() => {
                                    setOpen(false)
                                    router.history.push(chatAddress(chat))
                                }}
                            >
                                <MessageSquare />
                                Continue in chat
                            </Button>
                        )}
                    </DialogFooter>
                )}
            </DialogContent>
        </Dialog>
    )
}
