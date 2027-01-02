import type { Message } from "@kam/api"
import type { ReactNode } from "react"
import { conversationService } from "../../../../providers/registry"
import { AppMark } from "../../../../shared/components/AppMark"
import { Badge, Faces, Name } from "../../../../shared/components/People"
import { Markdown } from "../../../../shared/editor/Markdown"
import { fullText, timeText } from "../../../../shared/lib/dates"
import { productName } from "../../../../shared/lib/product"
import { MessageFiles } from "./MessageFiles"
import { textAndFiles } from "./messageRuns"

/** kam's own mark, in the place of a face, on what kam posted itself. */
export function OwnMark() {
    return (
        <span
            role="img"
            aria-label={productName}
            className="grid size-6 shrink-0 place-items-center rounded-[28%] border border-line bg-panel"
        >
            <AppMark size={15} />
        </span>
    )
}

/** When a message was sent, as a link to it in the chat service when there is one. */
export function SentAt({ message, className }: { message: Message; className?: string }) {
    const time = <time dateTime={message.sentAt}>{timeText(message.sentAt)}</time>
    return (
        <span
            className={"text-xs text-ink-faint " + (className ?? "")}
            title={fullText(message.sentAt)}
        >
            {message.url ? (
                <a href={message.url} target="_blank" rel="noreferrer" className="hover:underline">
                    {time}
                </a>
            ) : (
                time
            )}
            {message.editedAt && " · edited"}
        </span>
    )
}

/** Who wrote a message: by their name in kam when their account is linked, else as the chat service names them. */
function Author({ author, source }: { author: Message["author"]; source: string }) {
    const tag: ReactNode =
        author.kind === "app"
            ? "App"
            : author.kind !== "self" && !author.personId && conversationService(source)?.name
    return (
        <>
            <strong className="font-medium">
                <Name id={author.personId ?? undefined} name={author.name || "Someone"} />
            </strong>
            {tag && <Badge>{tag}</Badge>}
        </>
    )
}

/** What a message says, with its files under it. One stored before kam kept files names them in its text. */
function Body({ message, source }: { message: Message; source: string }) {
    const [words, files] = textAndFiles(message.text)
    return (
        <div className="wrap-anywhere">
            {words && <Markdown text={words} plain />}
            {files && (
                <div className="text-xs text-ink-faint">
                    <Markdown text={files} plain />
                </div>
            )}
            <MessageFiles message={message} source={source} />
        </div>
    )
}

/**
 * One message. continued: it goes on where the message above stopped, so it shows under that one's face and name,
 * and its time only while it is pointed at or holds the focus.
 */
export function MessageRow({
    message,
    source,
    continued = false,
}: {
    message: Message
    source: string
    continued?: boolean
}) {
    if (continued)
        return (
            <div className="group -mt-1.5 flex min-w-0 gap-2.5 pl-8.5 text-sm">
                <div className="min-w-0 flex-1">
                    <Body message={message} source={source} />
                </div>
                <SentAt
                    message={message}
                    className="shrink-0 opacity-0 group-focus-within:opacity-100 group-hover:opacity-100"
                />
            </div>
        )
    const name = message.author.name || "Someone"
    return (
        <div className="flex min-w-0 gap-2.5 text-sm">
            {message.author.kind === "self" ? (
                <OwnMark />
            ) : (
                <span className="mt-0.5 [--face-text:10px] [--face:24px]">
                    <Faces people={[{ id: message.author.personId ?? undefined, name }]} />
                </span>
            )}
            <div className="min-w-0 flex-1">
                <p className="flex flex-wrap items-center gap-x-1.5">
                    <Author author={message.author} source={source} />
                    <SentAt message={message} />
                </p>
                <Body message={message} source={source} />
            </div>
        </div>
    )
}
