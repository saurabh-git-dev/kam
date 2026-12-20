import { Plus } from "@kam/ui/icons"
import { useState } from "react"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { Tool } from "../../../../shared/files/Attachments/Tool"
import { confirm } from "../../../../shared/lib/confirm"
import { FileRow, LinkRow } from "../AttachmentRows"
import { FileView } from "../AttachmentRows/FileView"
import { usePanel } from "./context"

/** The item's own files and links below the description. Files of a comment stay with it, and images in the text stay
 * in the text. Nothing shows while there are none. */
export function ItemFiles({ description, add }: { description: string; add?: () => void }) {
    const { detail, url, at, canEdit, busy, write } = usePanel()
    const [viewing, setViewing] = useState("")
    if (!detail) return null
    // The description's text in the editor can be newer than what kam last read.
    const files = detail.attachments.filter(
        (file) => file.standalone && !description.includes(file.id),
    )
    const links = detail.links
    if (!files.length && !links.length) return null
    const base = url + "/attachments/"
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
        </section>
    )
}
