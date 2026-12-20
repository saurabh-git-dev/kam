import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import { itemDetailsOptions } from "../../../../shared/api/hooks/items"
import { FileRow, LinkRow } from "../AttachmentRows"
import { FileView } from "../AttachmentRows/FileView"

/** An item's files and links, read when its chip opens: open, about and download, without removing. */
export function Resources({ url }: { url: string }) {
    const { data, isError } = useQuery(itemDetailsOptions(url))
    const [viewing, setViewing] = useState("")
    if (isError) return <p role="alert">Unable to load details.</p>
    if (!data) return <p>Loading…</p>
    const base = url + "/attachments/"
    return (
        <>
            <strong>Attachments</strong>
            <ul>
                {data.attachments.map((file) => (
                    <FileRow
                        key={file.id}
                        file={file}
                        src={base + file.id}
                        view={() => setViewing(file.id)}
                    />
                ))}
                {data.links.map((link) => (
                    <LinkRow key={link.id} link={link} />
                ))}
            </ul>
            <FileView
                files={data.attachments}
                base={base}
                viewing={viewing}
                setViewing={setViewing}
            />
        </>
    )
}
