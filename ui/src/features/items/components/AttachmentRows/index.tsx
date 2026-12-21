import { Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { Download, FileArchive, FileText, Link2, Trash2 } from "@kam/ui/icons"
import type { ReactNode } from "react"
import {
    icons,
    kind,
    kindColors,
    type Attachment,
} from "../../../../shared/files/Attachments/kinds"
import { DownloadTool, Tool } from "../../../../shared/files/Attachments/Tool"
import type { DetailLink } from "../../hooks/itemAnswer"
import { FileAbout, LinkAbout } from "./About"

export type ItemLink = DetailLink

const archive = /\.(zip|tar|gz|tgz|bz2|xz|7z|rar)$/i
const documents = /\.(docx?|odt|rtf|xlsx?|ods|pptx?|odp)$/i

export function FileIcon({ file }: { file: Attachment }) {
    if (archive.test(file.fileName)) return <FileArchive className="text-muted-foreground" />
    if (documents.test(file.fileName)) return <FileText className="text-muted-foreground" />
    const type = kind(file)
    const Icon = icons[type]
    return <Icon className={kindColors[type] ?? "text-muted-foreground"} />
}

const rowLook =
    "flex min-h-8 items-center gap-1 rounded-md px-1.5 hover:bg-muted [&>svg]:mr-1 [&_svg]:size-3.75 [&_svg]:flex-none"
const nameLook = "min-w-0 grow truncate text-left text-(--link) hover:underline"

function Name({ text, children }: { text: string; children: React.ReactElement }) {
    return (
        <Tooltip delay={600}>
            <TooltipTrigger render={children} className={nameLook} />
            <TooltipContent className="wrap-anywhere">{text}</TooltipContent>
        </Tooltip>
    )
}

export function FileRow({
    file,
    src,
    view,
    remove,
    comment,
}: {
    file: Attachment
    src: string
    view: () => void
    remove?: () => void
    comment?: string
}) {
    return (
        <li className={rowLook}>
            <FileIcon file={file} />
            <Name text={file.fileName}>
                <button type="button" onClick={view}>
                    {file.fileName}
                </button>
            </Name>
            <FileAbout file={file} comment={comment} />
            <DownloadTool name={"Download " + file.fileName} href={src} fileName={file.fileName}>
                <Download />
            </DownloadTool>
            {remove && <RemoveTool name={file.fileName} remove={remove} />}
        </li>
    )
}

export function LinkRow({ link, remove }: { link: ItemLink; remove?: () => void }) {
    const name = link.title ?? link.url
    return (
        <li className={rowLook}>
            <Link2 className="text-muted-foreground" />
            <Name text={name}>
                <a href={link.url} target="_blank" rel="noopener noreferrer">
                    {name}
                </a>
            </Name>
            <LinkAbout link={link} />
            {remove && <RemoveTool name={name} remove={remove} />}
        </li>
    )
}

function RemoveTool({ name, remove }: { name: string; remove: () => void }): ReactNode {
    return (
        <Tool name={"Remove " + name} tip="Remove" onClick={remove}>
            <Trash2 />
        </Tool>
    )
}
