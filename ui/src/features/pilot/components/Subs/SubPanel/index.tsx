import type { Advice } from "@kam/api"
import { Badge, Button, Sheet, SheetContent, SheetTitle, Skeleton } from "@kam/ui"
import { Maximize2, X } from "@kam/ui/icons"
import type { ReactNode } from "react"
import { AppLink } from "../../../../../shared/components/AppLink"
import { ErrorText } from "../../../../../shared/components/ErrorText"
import { Markdown } from "../../../../../shared/editor/Markdown"
import { chatTitle } from "../../../chatTitle"
import { useSubPanel } from "../../../hooks/useSubPanel"
import { TipButton } from "../../../TipButton"
import { SubState } from "../SubState"
import { kinds, states } from "../states"
import { Actions, Tell } from "./Actions"
import { Body, Facts } from "./Body"
import { chatAddress } from "../../../../../shared/lib/chatAddress"

const sheetClass =
    "gap-0 overflow-hidden bg-bg text-sm shadow-[-8px_0_32px_#0002] data-[side=right]:w-[min(100vw,560px)] data-[side=right]:max-w-none data-[side=right]:sm:max-w-none min-[1280px]:data-[side=right]:w-160"

function Panel({
    title,
    close,
    header,
    children,
    footer,
}: {
    title: string
    close: () => void
    header: ReactNode
    children: ReactNode
    footer?: ReactNode
}) {
    return (
        <Sheet open onOpenChange={(next) => !next && close()}>
            <SheetContent showCloseButton={false} className={sheetClass}>
                <SheetTitle className="sr-only">{title}</SheetTitle>
                <header className="grid shrink-0 gap-1.5 border-b border-line px-4 py-3">
                    {header}
                </header>
                <div className="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)] content-start gap-4 overflow-y-auto p-4">
                    {children}
                </div>
                {footer}
            </SheetContent>
        </Sheet>
    )
}

const closeButton = (close: () => void) => (
    <TipButton label="Close" onClick={close}>
        <X />
    </TipButton>
)

/** One sub session beside the chat that started it: how it stands, its task, its result or why it has none, its notes
 * and its steps. The chat stays where it was. */
export function SubPanel({
    workspace,
    sub,
    close,
}: {
    workspace: string
    sub: string
    close: () => void
}) {
    const panel = useSubPanel(workspace, sub)
    const { chat, about } = panel
    return (
        <Panel
            title={chat.data ? chatTitle(chat.data.title) : "Sub session"}
            close={close}
            header={
                <>
                    <div className="flex min-h-7 items-center gap-2">
                        {about && (
                            <>
                                <SubState state={about.state} size={16} />
                                <span className="font-medium">{states[about.state].label}</span>
                                <Badge variant="outline">{kinds[about.kind]}</Badge>
                            </>
                        )}
                        <span className="ml-auto flex items-center gap-1.5">
                            <Actions panel={panel} />
                            <Button
                                size="icon-sm"
                                variant="ghost"
                                aria-label="Open as page"
                                title="Open as page"
                                render={<AppLink href={chatAddress(sub)} />}
                            >
                                <Maximize2 />
                            </Button>
                            {closeButton(close)}
                        </span>
                    </div>
                    {chat.data && (
                        <h2 className="text-base font-semibold wrap-anywhere">
                            {chatTitle(chat.data.title)}
                        </h2>
                    )}
                    {about && <Facts about={about} parent={chat.data?.parent} />}
                    <ErrorText error={panel.problem} />
                </>
            }
            footer={
                panel.canTell && (
                    <footer className="shrink-0 border-t border-line px-4 py-3">
                        <Tell panel={panel} />
                    </footer>
                )
            }
        >
            {chat.isPending && <Skeleton className="h-40 w-full" />}
            {chat.error && <p role="alert">This sub session is not available.</p>}
            {chat.data?.locked && (
                <p role="status">It is locked, because it read a project you can no longer open.</p>
            )}
            {chat.data && !chat.data.locked && (
                <Body chat={chat.data} canRunAgain={panel.canRunAgain} />
            )}
        </Panel>
    )
}

/** One question to the advisor and what it answered. It is no session: there is nothing to stop or run again. */
export function AdvicePanel({ advice, close }: { advice: Advice; close: () => void }) {
    return (
        <Panel
            title="Question to the advisor"
            close={close}
            header={
                <div className="flex min-h-7 items-center gap-2">
                    <span className="font-medium">Question to the advisor</span>
                    <Badge variant="outline">Advisor</Badge>
                    <span className="ml-auto">{closeButton(close)}</span>
                </div>
            }
        >
            <section className="grid grid-cols-[minmax(0,1fr)] gap-1.5">
                <h3 className="text-xs font-semibold tracking-wide text-ink-faint uppercase">
                    What Pilot asked
                </h3>
                <p className="wrap-anywhere whitespace-pre-wrap">{advice.question}</p>
            </section>
            <section className="grid grid-cols-[minmax(0,1fr)] gap-1.5">
                <h3 className="text-xs font-semibold tracking-wide text-ink-faint uppercase">
                    What the advisor answered
                </h3>
                {advice.answer ? (
                    <Markdown text={advice.answer} pilot />
                ) : (
                    <p className="text-ink-faint">It has not answered.</p>
                )}
            </section>
        </Panel>
    )
}
