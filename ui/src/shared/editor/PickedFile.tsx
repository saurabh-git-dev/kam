import { useEffect, useState, type ReactNode } from "react"
import { File as FileIcon, Paperclip, X } from "@kam/ui/icons"
import type { Attachment } from "../files/Attachments"

export const PickedFiles = ({ children }: { children: ReactNode }) => (
    <ul
        className="mt-2 flex flex-wrap gap-1.5 [&_img]:size-6 [&_img]:rounded-[3px] [&_img]:object-cover [&_li]:flex [&_li]:max-w-55 [&_li]:items-center [&_li]:gap-1.5 [&_li]:rounded-md [&_li]:border [&_li]:border-line [&_li]:px-1.5 [&_li]:py-0.75 [&_li]:text-xs [&_span]:truncate"
        aria-label="Attached files"
    >
        {children}
    </ul>
)

/** Without `remove` the file only shows. */
export function PickedFile({
    file,
    busy = false,
    remove,
}: {
    file: File
    busy?: boolean
    remove?: () => void
}) {
    const [picture, setPicture] = useState("")
    useEffect(() => {
        if (!file.type.startsWith("image/")) return
        const address = URL.createObjectURL(file)
        // oxlint-disable-next-line react/set-state-in-effect -- the address of a picked picture lives only until the file changes
        setPicture(address)
        return () => URL.revokeObjectURL(address)
    }, [file])
    return (
        <li title={file.name}>
            {picture ? (
                <img alt="" src={picture} onError={() => setPicture("")} />
            ) : (
                <FileIcon size={14} />
            )}
            <span>{file.name}</span>
            {remove && (
                <button
                    type="button"
                    aria-label={"Remove " + file.name}
                    disabled={busy}
                    onClick={remove}
                >
                    <X size={13} />
                </button>
            )}
        </li>
    )
}

/** The files of a form: those it already had, which are removed on saving, and the new ones. */
export function FormFiles({
    kept,
    files,
    busy,
    removeKept,
    remove,
}: {
    kept: Attachment[]
    files: File[]
    busy: boolean
    removeKept: (id: string) => void
    remove: (file: File) => void
}) {
    if (!kept.length && !files.length) return null
    return (
        <PickedFiles>
            {kept.map((file) => (
                <li key={file.id} title={file.fileName}>
                    <Paperclip size={14} />
                    <span>{file.fileName}</span>
                    <button
                        type="button"
                        aria-label={"Remove " + file.fileName}
                        disabled={busy}
                        onClick={() => removeKept(file.id)}
                    >
                        <X size={13} />
                    </button>
                </li>
            ))}
            {files.map((file, index) => (
                <PickedFile
                    key={index + file.name}
                    file={file}
                    busy={busy}
                    remove={() => remove(file)}
                />
            ))}
        </PickedFiles>
    )
}
