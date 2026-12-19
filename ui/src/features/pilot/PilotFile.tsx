import type { ReactNode } from "react"
import { Thumb } from "../../shared/files/Attachments/Thumb"
import { bytes } from "../../shared/files/Attachments/kinds"

/** A file in a chat or on a suggestion: its picture or icon, its name and size. `children` go after it. */
export function PilotFile({
    name,
    mediaType,
    size,
    src,
    children,
}: {
    name: string
    mediaType: string
    size: number
    src: string
    children?: ReactNode
}) {
    const file = {
        id: src,
        fileName: name,
        sizeBytes: size,
        mediaType,
        sha256: "",
        modifiedMs: 0,
        uploader: "",
        createdAt: "",
    }
    return (
        <span className="inline-flex min-w-0 items-center gap-2 align-middle" title={name}>
            <Thumb file={file} src={src} report={() => {}} layout="list" />
            <span className="grid min-w-0">
                <span className="truncate">{name}</span>
                <small className="text-muted">{bytes(size)}</small>
            </span>
            {children}
        </span>
    )
}
