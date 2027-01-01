import type { Message, MessageFile } from "@kam/api"
import { Download } from "@kam/ui/icons"
import { conversationService } from "../../../../providers/registry"
import { bytes, CommentFiles, kind } from "../../../../shared/files/Attachments"
import { icons } from "../../../../shared/files/Attachments/kinds"
import { DownloadTool } from "../../../../shared/files/Attachments/Tool"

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
const isPicture = (file: MessageFile) => file.state === "stored" && kindOf(file) === "image"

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
    const kept = file.state === "stored"
    const missing = !kept && file.state !== "waiting"
    const about = [file.size > 0 && bytes(file.size), notes[file.state]].filter(Boolean)
    return (
        <li
            className={
                "flex max-w-md min-w-0 items-center gap-2 rounded-md border border-line px-2.5 py-1.5" +
                (missing ? " border-dashed text-muted" : "")
            }
        >
            <Icon size={15} className="shrink-0 text-muted" />
            <span className="min-w-0 flex-1">
                <span className="block truncate" title={file.name}>
                    {file.name}
                </span>
                <small className="block text-xs text-muted">{about.join(" · ")}</small>
            </span>
            {kept && (
                <DownloadTool name={"Download " + file.name} href={file.url} fileName={file.name}>
                    <Download />
                </DownloadTool>
            )}
            {missing && message.url && (
                <a
                    href={message.url}
                    target="_blank"
                    rel="noreferrer"
                    className="shrink-0 text-xs text-(--link) hover:underline"
                >
                    Open in {conversationService(source)?.name ?? "the chat service"}
                </a>
            )}
        </li>
    )
}

/** The files of a message: stored pictures as thumbnails that open in the viewer, every other file as a row. */
export function MessageFiles({ message, source }: { message: Message; source: string }) {
    const pictures = message.files.filter(isPicture)
    const others = message.files.filter((file) => !isPicture(file))
    return (
        <>
            <CommentFiles
                base=""
                files={pictures.map((file) => ({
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
