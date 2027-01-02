import type { Message, MessageFile } from "@kam/api"
import { conversationService } from "../../../../providers/registry"
import { bytes, CommentFiles, kind } from "../../../../shared/files/Attachments"
import { icons } from "../../../../shared/files/Attachments/kinds"

/** What a file's row says besides its size: why kam does not have it, or that it is on its way. */
const notes: Record<MessageFile["state"], string> = {
    stored: "",
    waiting: "Being fetched",
    too_large: "Too large to keep",
    gone: "No longer in the chat service",
    failed: "Could not be fetched",
    off: "Files were not kept here",
    secret: "Not kept: it seems to contain a password or key",
}

const kindOf = (file: MessageFile) => kind({ fileName: file.name, mediaType: file.mediaType })
const isKept = (file: MessageFile) => file.state === "stored"

/** A file kam does not have, or not yet. */
function FileRow({
    file,
    message,
    source,
}: {
    file: MessageFile
    message: Message
    source: string
}) {
    const Icon = icons[kindOf(file)]
    const missing = file.state !== "waiting"
    const about = [file.size > 0 && bytes(file.size), notes[file.state]].filter(Boolean)
    return (
        <li
            className={
                "flex max-w-md min-w-0 items-center gap-2 rounded-md border border-line px-2.5 py-1.5" +
                (missing ? " border-dashed text-ink-faint" : "")
            }
        >
            <Icon size={15} className="shrink-0 text-ink-faint" />
            <span className="min-w-0 flex-1">
                <span className="block truncate" title={file.name}>
                    {file.name}
                </span>
                <small className="block text-xs text-ink-faint">{about.join(" · ")}</small>
            </span>
            {missing && message.url && (
                <a
                    href={message.url}
                    target="_blank"
                    rel="noreferrer"
                    className="shrink-0 text-xs text-primary-text hover:underline"
                >
                    Open in {conversationService(source)?.name ?? "the chat service"}
                </a>
            )}
        </li>
    )
}

/**
 * The files of a message. A stored one opens in the viewer as a file of a comment does, so a picture is seen, a video
 * or a recording played and a document read without a download. One that kam does not have is a row that says why.
 */
export function MessageFiles({ message, source }: { message: Message; source: string }) {
    const kept = message.files.filter(isKept)
    const others = message.files.filter((file) => !isKept(file))
    return (
        <>
            <CommentFiles
                base=""
                files={kept.map((file) => ({
                    id: file.url,
                    fileName: file.name,
                    sizeBytes: file.size,
                    mediaType: file.mediaType,
                    sha256: "",
                    modifiedMs: 0,
                    uploader: message.author.name || "Someone",
                    createdAt: message.sentAt,
                }))}
            />
            {others.length > 0 && (
                <ul aria-label="Files" className="mt-1.5 grid gap-1.5 text-sm">
                    {others.map((file, i) => (
                        <FileRow key={i} file={file} message={message} source={source} />
                    ))}
                </ul>
            )}
        </>
    )
}
