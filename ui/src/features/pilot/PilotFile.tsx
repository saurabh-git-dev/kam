import { useState, type ReactNode } from "react"
import { Download } from "@kam/ui/icons"
import { Thumb } from "../../shared/files/Attachments/Thumb"
import { DownloadTool } from "../../shared/files/Attachments/Tool"
import { Viewer } from "../../shared/files/Attachments/Viewer"
import { bytes, type Shown } from "../../shared/files/Attachments/kinds"

export type ChatFile = { name: string; mediaType: string; size: number; src: string }

const shown = (file: ChatFile): Shown => ({
    id: file.src,
    fileName: file.name,
    sizeBytes: file.size,
    mediaType: file.mediaType,
    sha256: "",
    modifiedMs: 0,
    uploader: "",
    createdAt: "",
})

/** The preview of one of the files. Its arrows go through the others; show(-1) closes it. */
export function PilotFileViewer({
    files,
    at,
    show,
}: {
    files: ChatFile[]
    at: number
    show: (at: number) => void
}) {
    const [meta, setMeta] = useState("")
    const file = files[at]
    return (
        <Viewer
            key={file.src}
            file={shown(file)}
            src={file.src}
            count={files.length}
            index={at}
            meta={meta}
            report={setMeta}
            move={(step) => {
                setMeta("")
                show((at + step + files.length) % files.length)
            }}
            close={() => show(-1)}
        />
    )
}

export function PilotFile({
    name,
    mediaType,
    size,
    src,
    download,
    open,
    children,
}: ChatFile & {
    /** Shows the icon that downloads the file. */
    download?: boolean
    /** Opens the preview among other files. Left out, the file opens alone. */
    open?: () => void
    children?: ReactNode
}) {
    const file = { name, mediaType, size, src }
    const [alone, setAlone] = useState(false)
    return (
        <span className="relative inline-flex min-w-0 items-center gap-2 align-middle" title={name}>
            <Thumb file={shown(file)} src={src} report={() => {}} layout="list" />
            <span className="grid min-w-0 flex-1">
                {/* Its area covers the whole file, so a click anywhere opens the preview. */}
                <button
                    type="button"
                    aria-label={"Preview " + name}
                    className="truncate text-left after:absolute after:inset-0 hover:text-primary-text"
                    onClick={open ?? (() => setAlone(true))}
                >
                    {name}
                </button>
                <span className="flex items-center justify-between gap-2">
                    <small className="text-ink-faint">{bytes(size)}</small>
                    {download && (
                        <DownloadTool
                            name={"Download " + name}
                            href={src}
                            fileName={name}
                            className="relative size-5 [&_svg]:size-3.5"
                        >
                            <Download />
                        </DownloadTool>
                    )}
                </span>
            </span>
            {children && <span className="relative flex">{children}</span>}
            {alone && <PilotFileViewer files={[file]} at={0} show={() => setAlone(false)} />}
        </span>
    )
}
