import { Plus } from "@kam/ui/icons"
import { useState } from "react"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { Button } from "@kam/ui"
import { confirm } from "../../../../shared/lib/confirm"
import { FileRow, LinkRow } from "../AttachmentRows"
import { FileView } from "../AttachmentRows/FileView"
import { AddAttachment } from "./AddAttachment"
import { usePanel, type Detail } from "./context"

/** Files of a comment stay with it, and images in the text stay in the text. */
export const shownFiles = (detail: Detail, description: string) =>
    // The description's text in the editor can be newer than what kam last read.
    detail.attachments.filter((file) => file.standalone && !description.includes(file.id))

/** The item's own files and links, then adding one. */
export function ItemFiles({ description }: { description: string }) {
    const { detail, url, at, canEdit, busy, write } = usePanel()
    const [viewing, setViewing] = useState("")
    const [adding, setAdding] = useState(false)
    if (!detail) return null
    const files = shownFiles(detail, description)
    const links = detail.links
    const base = url + "/attachments/"
    const remove = (title: string, run: () => Promise<unknown>) =>
        confirm({ title: "Remove " + title + "?", action: "Remove", danger: true }, () =>
            write.mutate({ run }),
        )
    return (
        <div role="group" aria-label="Attachments" className="text-sm">
            {!files.length && !links.length && !canEdit && (
                <p className="px-2 text-ink-faint">No files or links</p>
            )}
            <ul>
                {files.map((file) => (
                    <FileRow
                        key={file.id}
                        file={file}
                        src={base + file.id}
                        view={() => setViewing(file.id)}
                        remove={
                            canEdit && !busy
                                ? () =>
                                      remove(file.fileName, () =>
                                          itemsApi.removeAttachment({ ...at, attachment: file.id }),
                                      )
                                : undefined
                        }
                    />
                ))}
                {links.map((link) => (
                    <LinkRow
                        key={link.id}
                        link={link}
                        remove={
                            canEdit && !busy
                                ? () =>
                                      remove(link.title ?? link.url, () =>
                                          itemsApi.removeItemLink({ ...at, link: link.id }),
                                      )
                                : undefined
                        }
                    />
                ))}
            </ul>
            <FileView files={files} base={base} viewing={viewing} setViewing={setViewing} />
            {canEdit && detail.attachmentsEnabled && (
                <Button
                    variant="ghost"
                    size="xs"
                    className="mt-1"
                    disabled={busy}
                    onClick={() => setAdding(true)}
                >
                    <Plus size={14} />
                    Attach a file or link
                </Button>
            )}
            {adding && <AddAttachment close={() => setAdding(false)} />}
        </div>
    )
}
