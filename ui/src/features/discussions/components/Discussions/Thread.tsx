import type { Message, Thread } from "@kam/api"
import { Button } from "@kam/ui"
import { WorkflowIcon } from "@kam/ui/workflow"
import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import { conversationService } from "../../../../providers/registry"
import { showDiscussionThreadOptions } from "../../../../shared/api/hooks/discussions"
import { AppLink } from "../../../../shared/components/AppLink"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Badge, Faces, Name } from "../../../../shared/components/People"
import { Markdown } from "../../../../shared/editor/Markdown"
import { fullText, timeText } from "../../../../shared/lib/dates"
import { chipLook } from "../../../items/Chip"

/** Who wrote a message: by their name in kam when their account is linked, else as the chat service names them. */
function Author({ author, source }: { author: Message["author"]; source: string }) {
    const name = author.name || "Someone"
    const tag =
        author.kind === "app" || author.kind === "self"
            ? "App"
            : !author.personId && (conversationService(source)?.name ?? "")
    return (
        <>
            <strong className="font-medium">
                <Name id={author.personId ?? undefined} name={name} />
            </strong>
            {tag && <Badge>{tag}</Badge>}
        </>
    )
}

/** The work item an entry of kam is about, for someone who may open it. */
function ItemChip({ item }: { item: NonNullable<Message["item"]> }) {
    const key = item.projectKey + "-" + item.number
    return (
        <AppLink
            href={"/projects/" + encodeURIComponent(item.projectKey) + "?item=" + key}
            className={chipLook + " mt-1 hover:bg-soft"}
        >
            <WorkflowIcon icon={item.stateIcon} />
            <span className="text-muted">{key}</span>
            {item.title}
            <span className="text-muted">· {item.state}</span>
        </AppLink>
    )
}

function MessageRow({ message, source }: { message: Message; source: string }) {
    const name = message.author.name || "Someone"
    const time = <time dateTime={message.sentAt}>{timeText(message.sentAt)}</time>
    return (
        <div
            className={
                "flex min-w-0 gap-2.5 text-sm " +
                (message.aboutItem ? "border-l-2 border-accent pl-2.5" : "")
            }
        >
            <span className="mt-0.5 [--face-text:10px] [--face:24px]">
                <Faces people={[{ id: message.author.personId ?? undefined, name }]} />
            </span>
            <div className="min-w-0 flex-1">
                <p className="flex flex-wrap items-center gap-x-1.5">
                    <Author author={message.author} source={source} />
                    <span className="text-xs text-muted" title={fullText(message.sentAt)}>
                        {message.url ? (
                            <a
                                href={message.url}
                                target="_blank"
                                rel="noreferrer"
                                className="hover:underline"
                            >
                                {time}
                            </a>
                        ) : (
                            time
                        )}
                        {message.editedAt && " · edited"}
                    </span>
                </p>
                <div className="wrap-anywhere">
                    <Markdown text={message.text} plain />
                </div>
                {message.item && <ItemChip item={message.item} />}
            </div>
        </div>
    )
}

/**
 * One thread: its first message with the replies under it. Replies left out are read when asked for. Nothing can be
 * written here.
 */
export function ThreadMessages({
    channel,
    thread,
    source,
}: {
    channel: string
    thread: Thread
    source: string
}) {
    const [unfolded, setUnfolded] = useState(false)
    const whole = useQuery({
        ...showDiscussionThreadOptions(channel, thread.key),
        enabled: unfolded,
    })
    const shown = whole.data ?? thread
    const [first, ...replies] = shown.messages
    if (!first) return null
    return (
        <div className="grid gap-2.5">
            <MessageRow message={first} source={source} />
            {replies.length > 0 && (
                <div className="ml-3 grid gap-2.5 border-l border-line pl-5.5">
                    {replies.map((reply, i) => (
                        <div key={reply.key} className="grid gap-2.5">
                            {/* The replies left out are between the first and the last two. */}
                            {i === 1 && shown.folded > 0 && (
                                <Button
                                    variant="link"
                                    className="h-auto justify-self-start p-0 text-xs"
                                    disabled={whole.isFetching}
                                    onClick={() => setUnfolded(true)}
                                >
                                    Show {shown.folded} more{" "}
                                    {shown.folded === 1 ? "reply" : "replies"}
                                </Button>
                            )}
                            <MessageRow message={reply} source={source} />
                        </div>
                    ))}
                </div>
            )}
            <ErrorText error={whole.error} className="text-sm text-destructive" />
        </div>
    )
}
