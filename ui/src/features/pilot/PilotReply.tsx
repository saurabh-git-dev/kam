import { Badge, buttonVariants, Spinner, Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { Bot, Lock } from "@kam/ui/icons"
import { CopyText } from "../../shared/components/CopyLink"
import { pilotMarkdown } from "../../shared/editor/pilotText"
import { botFace, faces, Name, programFace } from "../../shared/components/People"
import { AppLink } from "../../shared/components/AppLink"
import { Markdown } from "../../shared/editor/Markdown"
import { currentWorkspace } from "../../shared/lib/batch"
import { SessionSuggestions } from "./SessionSuggestions"
import { chatAddress } from "../../shared/lib/chatAddress"
import { LivelyMark } from "../../shared/lively/LivelyMark"

/** Pilot's answer to a comment that asked it. message, chat, suggests and privateAnswer are only for who asked. */
export type Reply = {
    questionId: number
    answerId: number | null
    personId: string
    person: string
    status: string
    message: string
    chat: string
    suggests: boolean
    privateAnswer: string
}

export function PilotWaiting({ reply }: { reply?: Reply }) {
    if (reply?.status === "running")
        return (
            <p role="status" className="mt-2 flex items-center gap-2 text-sm text-ink-faint">
                <LivelyMark size={22} loop="think" off={<Spinner className="size-3.5" />} />
                Pilot is working on an answer…
            </p>
        )
    return reply?.status === "failed" && reply.message ? (
        <p role="alert" className="mt-2 text-sm">
            {reply.message} <span className="text-ink-faint">Only you see this.</span>
        </p>
    ) : null
}

/** Under Pilot's answer, for the person who asked. Nobody else gets the chat behind it. */
export function PilotPrivate({ reply, workspace }: { reply?: Reply; workspace: string }) {
    if (!reply?.chat) return null
    return (
        <div className="mt-3 grid gap-2">
            {reply.suggests && (
                <>
                    <small className="text-ink-faint">Only you see these suggestions.</small>
                    <SessionSuggestions workspace={workspace} chat={reply.chat} />
                </>
            )}
            <AppLink
                className="justify-self-start text-sm text-primary-text hover:underline"
                href={chatAddress(reply.chat)}
            >
                Continue privately in Pilot
            </AppLink>
        </div>
    )
}

export const privateAnswer = (reply?: Reply) =>
    reply?.status === "done" && reply.privateAnswer ? reply : undefined

/**
 * The private part of Pilot's answer, which only the person who asked sees, drawn like Pilot's other replies. Pilot
 * wrote it with that person's whole access, so it is no comment: it has no link, and nobody can reply to it.
 */
export function PilotPrivateAnswer({ reply }: { reply: Reply }) {
    const why =
        "Only visible to you. Pilot read with your access here, also what not everyone on this item can open, so this part is not posted for the others."
    return (
        <li className="mb-5.5 flex items-start gap-3 [--face-ring:0_0_0_2px_var(--k-bg)] [--face-text:10px] [--face:28px] [&_.kam-prose]:my-1.5 [&_time]:text-[11px] [&_time]:text-ink-faint">
            <span className={faces} title="Pilot" aria-label="Pilot" role="img">
                <span className={programFace + " " + botFace}>
                    <Bot aria-hidden />
                </span>
            </span>
            <div className="min-w-0 flex-1">
                <div className="flex items-start gap-1">
                    <div className="min-w-0 flex-1">
                        <strong>Pilot</strong>
                        <span className="text-ink-faint">
                            {" "}
                            asked by <Name id={reply.personId} name={reply.person} />
                        </span>
                        <Tooltip>
                            <TooltipTrigger
                                render={
                                    <Badge
                                        variant="outline"
                                        className="ml-1.5 text-ink-faint"
                                        tabIndex={0}
                                        aria-label={"Private. " + why}
                                    />
                                }
                            >
                                <Lock aria-hidden />
                                Private
                            </TooltipTrigger>
                            <TooltipContent>{why}</TooltipContent>
                        </Tooltip>
                    </div>
                    <div className="flex max-w-1/2 flex-wrap items-center text-ink-faint [&_button]:size-5.5 max-[721px]:[&_button]:h-9 max-[721px]:[&_button]:w-8">
                        <CopyText
                            label="Copy Pilot’s answer as Markdown"
                            title="Copy as Markdown"
                            text={() => pilotMarkdown(reply.privateAnswer)}
                            done="Markdown copied"
                            className={buttonVariants({ variant: "ghost", size: "icon-xs" })}
                        />
                    </div>
                </div>
                <Markdown text={reply.privateAnswer} pilot />
                {reply.chat && (
                    <p className="mt-2 text-xs">
                        <AppLink
                            className="text-primary-text hover:underline"
                            href={chatAddress(reply.chat)}
                        >
                            Continue privately in Pilot
                        </AppLink>
                    </p>
                )}
                {reply.suggests && reply.chat && (
                    <div className="mt-2">
                        <SessionSuggestions workspace={currentWorkspace()} chat={reply.chat} />
                    </div>
                )}
            </div>
        </li>
    )
}
