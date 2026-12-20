import { Badge, buttonVariants, Spinner, Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { Bot, Lock } from "@kam/ui/icons"
import { CopyText } from "../../shared/components/linked"
import { pilotMarkdown } from "../../shared/editor/pilotText"
import { botFace, faces, Name, programFace } from "../../shared/components/People"
import { AppLink } from "../../shared/components/AppLink"
import { Markdown } from "../../shared/editor/Markdown"
import { currentWorkspace } from "../../shared/lib/batch"
import { ChatSuggestions } from "./PilotSuggestions"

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

/** Under a comment that asks Pilot something, until the answer is there. */
export function PilotWaiting({ reply }: { reply?: Reply }) {
    if (reply?.status === "running")
        return (
            <p role="status" className="mt-2 flex items-center gap-2 text-sm text-muted">
                <Spinner className="size-3.5" />
                Pilot is working on an answer…
            </p>
        )
    return reply?.status === "failed" && reply.message ? (
        <p role="alert" className="mt-2 text-sm">
            {reply.message} <span className="text-muted">Only you see this.</span>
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
                    <small className="text-muted">Only you see these suggestions.</small>
                    <ChatSuggestions workspace={workspace} chat={reply.chat} />
                </>
            )}
            <AppLink
                className="justify-self-start text-sm text-accent hover:underline"
                href={"/pilot?chat=" + reply.chat}
            >
                Continue privately in Pilot
            </AppLink>
        </div>
    )
}

/** The answer that only the person who asked sees, if there is one. */
export const privateAnswer = (reply?: Reply) =>
    reply?.status === "done" && reply.privateAnswer ? reply : undefined

/**
 * Pilot's answer that only the person who asked sees, drawn like Pilot's other replies. It read a project that keeps
 * Pilot's findings out of other projects' comments, so it is no comment: it has no link, and nobody can reply to it.
 */
export function PilotPrivateAnswer({ reply }: { reply: Reply }) {
    const why =
        "Only visible to you. Pilot read a project that keeps its findings out of other projects’ comments, so this answer is not posted for the others on this item."
    return (
        <li className="mb-5.5 flex items-start gap-3 [--face-ring:0_0_0_2px_var(--background)] [--face-text:10px] [--face:28px] [&_.kam-prose]:my-1.5 [&_time]:text-[11px] [&_time]:text-muted-foreground">
            <span className={faces} title="Pilot (bot)" aria-label="Pilot (bot)" role="img">
                <span className={programFace + " " + botFace}>
                    <Bot aria-hidden />
                </span>
            </span>
            <div className="min-w-0 flex-1">
                <div className="flex items-start gap-1">
                    <div className="min-w-0 flex-1">
                        <strong>Pilot</strong>
                        <Badge variant="outline" className="ml-1.5 text-muted">
                            Bot
                        </Badge>
                        <span className="text-muted">
                            {" "}
                            asked by <Name id={reply.personId} name={reply.person} />
                        </span>
                        <Tooltip>
                            <TooltipTrigger
                                render={
                                    <Badge
                                        variant="outline"
                                        className="ml-1.5 text-muted"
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
                    <div className="flex max-w-1/2 flex-wrap items-center text-muted-foreground [&_button]:size-5.5 max-[721px]:[&_button]:h-9 max-[721px]:[&_button]:w-8">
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
                            className="text-accent hover:underline"
                            href={"/pilot?chat=" + reply.chat}
                        >
                            Continue privately in Pilot
                        </AppLink>
                    </p>
                )}
                {reply.suggests && reply.chat && (
                    <div className="mt-2">
                        <ChatSuggestions workspace={currentWorkspace()} chat={reply.chat} />
                    </div>
                )}
            </div>
        </li>
    )
}
