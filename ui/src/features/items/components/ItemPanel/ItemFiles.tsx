import { Download, FileArchive, FileText, Link2, Plus, Trash2 } from "@kam/ui/icons"
import { useState } from "react"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { Viewer } from "../../../../shared/files/Attachments"
import {
    icons,
    kind,
    kindColors,
    type Attachment,
} from "../../../../shared/files/Attachments/kinds"
import { DownloadTool, Tool } from "../../../../shared/files/Attachments/Tool"
import { confirm } from "../../../../shared/lib/confirm"
import { usePanel } from "./context"

const archive = /\.(zip|tar|gz|tgz|bz2|xz|7z|rar)$/i
const documents = /\.(docx?|odt|rtf|xlsx?|ods|pptx?|odp)$/i

/** The icon of a file by its type: image, PDF, document, archive or other. */
function FileIcon({ file }: { file: Attachment }) {
    if (archive.test(file.fileName)) return <FileArchive className="text-muted-foreground" />
    if (documents.test(file.fileName)) return <FileText className="text-muted-foreground" />
    const type = kind(file)
    const Icon = icons[type]
    return <Icon className={kindColors[type] ?? "text-muted-foreground"} />
}

const row =
    "flex min-h-8 items-center gap-2 rounded-md px-1.5 hover:bg-muted [&_svg]:size-3.75 [&_svg]:flex-none"
const name = "min-w-0 grow truncate text-left text-(--link) hover:underline"

/** The item's own files and links below the description. Files of a comment stay with it, and images in the text stay
 * in the text. Nothing shows while there are none. */
export function ItemFiles({ description, add }: { description: string; add?: () => void }) {
    const { detail, url, at, canEdit, busy, write } = usePanel()
    const [viewing, setViewing] = useState("")
    if (!detail) return null
    const files = detail.attachments.filter(
        (file) => file.commentId === 0 && !description.includes(file.id),
    )
    const links = detail.links
    if (!files.length && !links.length) return null
    const base = url + "/attachments/"
    const index = files.findIndex((file) => file.id === viewing)
    const remove = (title: string, run: () => Promise<unknown>) =>
        confirm({ title: "Remove " + title + "?", action: "Remove", danger: true }, () =>
            write.mutate({ run }),
        )
    return (
        <section aria-label="Attachments" className="mt-4 text-[13px]">
            <h3 className="mb-1 flex items-center text-sm font-semibold">
                Attachments
                {add && (
                    <span className="ml-auto">
                        <Tool name="Add a file or link" tip="Add" onClick={add} disabled={busy}>
                            <Plus />
                        </Tool>
                    </span>
                )}
            </h3>
            <ul>
                {files.map((file) => (
                    <li key={file.id} className={row}>
                        <FileIcon file={file} />
                        <button type="button" className={name} onClick={() => setViewing(file.id)}>
                            {file.fileName}
                        </button>
                        <DownloadTool
                            name={"Download " + file.fileName}
                            href={base + file.id}
                            fileName={file.fileName}
                        >
                            <Download />
                        </DownloadTool>
                        {canEdit && (
                            <Tool
                                name={"Remove " + file.fileName}
                                tip="Remove"
                                disabled={busy}
                                onClick={() =>
                                    remove(file.fileName, () =>
                                        itemsApi.removeAttachment({ ...at, attachment: file.id }),
                                    )
                                }
                            >
                                <Trash2 />
                            </Tool>
                        )}
                    </li>
                ))}
                {links.map((link) => (
                    <li key={link.id} className={row}>
                        <Link2 className="text-muted-foreground" />
                        <a
                            href={link.url}
                            target="_blank"
                            rel="noopener noreferrer"
                            className={name}
                        >
                            {link.title ?? link.url}
                        </a>
                        {canEdit && (
                            <Tool
                                name={"Remove " + (link.title ?? link.url)}
                                tip="Remove"
                                disabled={busy}
                                onClick={() =>
                                    remove(link.title ?? link.url, () =>
                                        itemsApi.removeItemLink({ ...at, link: link.id }),
                                    )
                                }
                            >
                                <Trash2 />
                            </Tool>
                        )}
                    </li>
                ))}
            </ul>
            {index >= 0 && (
                <Viewer
                    key={viewing}
                    file={files[index]}
                    src={base + viewing}
                    count={files.length}
                    index={index}
                    meta=""
                    report={() => undefined}
                    move={(step) =>
                        setViewing(files[(index + step + files.length) % files.length].id)
                    }
                    close={() => setViewing("")}
                />
            )}
        </section>
    )
}
