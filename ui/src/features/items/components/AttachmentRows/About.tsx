import { Popover, PopoverContent, PopoverTrigger } from "@kam/ui"
import { Copy, Info } from "@kam/ui/icons"
import { useState, type ReactNode } from "react"
import { Copied, useCopied } from "../../../../shared/components/Loading"
import { bytes, kind, type Attachment } from "../../../../shared/files/Attachments/kinds"
import { toolLook } from "../../../../shared/files/Attachments/Tool"
import { copy } from "../../../../shared/lib/copy"
import { agoText, fullText } from "../../../../shared/lib/dates"
import type { ItemLink } from "."

const kindWords = {
    image: "image",
    video: "video",
    audio: "audio",
    pdf: "document",
    text: "text file",
}

/** What a file is, such as "PNG image". */
export function typeText(file: Attachment) {
    const ext = /\.([a-z0-9]{1,8})$/i.exec(file.fileName)?.[1].toUpperCase()
    const word = kindWords[kind(file) as keyof typeof kindWords] ?? "file"
    return ext ? ext + " " + word : word.charAt(0).toUpperCase() + word.slice(1)
}

function When({ at }: { at?: string | null }) {
    if (!at) return <>unknown</>
    return (
        <time dateTime={at} title={fullText(at)}>
            {agoText(at)}
        </time>
    )
}

/** An info button that opens a small popover of label and value rows. */
function About({ name, rows }: { name: string; rows: [string, ReactNode][] }) {
    return (
        <Popover>
            <PopoverTrigger className={toolLook} aria-label={"About " + name} title="About">
                <Info />
            </PopoverTrigger>
            <PopoverContent align="end" className="z-70 w-64 gap-1.5 text-[12px]">
                <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-3 gap-y-1.5">
                    {rows.map(([label, value]) => [
                        <dt key={label + ":"} className="text-muted-foreground">
                            {label}
                        </dt>,
                        <dd key={label} className="min-w-0 wrap-anywhere">
                            {value}
                        </dd>,
                    ])}
                </dl>
            </PopoverContent>
        </Popover>
    )
}

export function FileAbout({ file, comment }: { file: Attachment; comment?: string }) {
    const rows: [string, ReactNode][] = [
        ["Added by", file.uploader || "unknown"],
        ["Added", <When key="when" at={file.createdAt} />],
        ["Type", typeText(file)],
        ["Size", bytes(file.sizeBytes)],
    ]
    if (file.commentId)
        rows.push([
            "From",
            comment ? (
                <a key="from" href={comment} className="text-(--link) hover:underline">
                    a comment
                </a>
            ) : (
                "a comment"
            ),
        ])
    return <About name={file.fileName} rows={rows} />
}

export function LinkAbout({ link }: { link: ItemLink }) {
    const [copied, setCopied] = useCopied()
    const [failed, setFailed] = useState(false)
    return (
        <About
            name={link.title ?? link.url}
            rows={[
                ["Added by", link.addedBy || "unknown"],
                ["Added", <When key="when" at={link.createdAt} />],
                [
                    "Address",
                    <span key="url" className="relative">
                        {link.url}{" "}
                        <button
                            type="button"
                            className="inline-flex align-middle text-muted-foreground hover:text-(--link) [&_svg]:size-3.5"
                            aria-label="Copy the address"
                            title="Copy"
                            onClick={() => copy(link.url).then(setCopied, () => setFailed(true))}
                        >
                            <Copy />
                        </button>
                        <Copied show={copied} />
                        {failed && <span role="alert"> Could not copy. Select the address.</span>}
                    </span>,
                ],
            ]}
        />
    )
}
