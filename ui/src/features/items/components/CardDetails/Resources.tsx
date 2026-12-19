import { useQuery } from "@tanstack/react-query"
import { Download, ExternalLink, Link2, Paperclip } from "@kam/ui/icons"
import { itemDetailsOptions } from "../../../../shared/api/hooks/items"
import { popupRow } from "./DetailChip"

const kilobytes = Intl.NumberFormat(undefined, { maximumFractionDigits: 1 })

/** The attachments or the links of an item, read when its chip opens. */
export function Resources({ url, files }: { url: string; files: boolean }) {
    const { data, isError } = useQuery(itemDetailsOptions(url))
    if (isError) return <p role="alert">Unable to load details.</p>
    if (!data) return <p>Loading…</p>
    if (files)
        return (
            <>
                <strong>Attachments</strong>
                {data.attachments.map((f) => (
                    <a
                        key={f.id}
                        className={popupRow}
                        href={url + "/attachments/" + f.id}
                        download={f.fileName}
                    >
                        <Paperclip size={14} />
                        <span>
                            {f.fileName}
                            <small>
                                {kilobytes.format(f.sizeBytes / 1024)} KB · {f.uploader}
                            </small>
                        </span>
                        <Download size={14} className="ml-auto" />
                    </a>
                ))}
            </>
        )
    return (
        <>
            <strong>Links</strong>
            {data.links.map((l) => (
                <a key={l.id} className={popupRow} href={l.url} target="_blank" rel="noreferrer">
                    <Link2 size={14} />
                    <span>
                        {l.title || l.url}
                        {l.title && <small>{l.url}</small>}
                    </span>
                    <ExternalLink size={14} className="ml-auto" />
                </a>
            ))}
        </>
    )
}
