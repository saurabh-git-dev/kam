import { useEffect, useState } from "react"
import { File as FileIcon, X } from "@kam/ui/icons"

/** A file picked for a comment or a page, before it is sent. */
export function PickedFile({
    file,
    busy,
    remove,
}: {
    file: File
    busy: boolean
    remove: () => void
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
            <button
                type="button"
                aria-label={"Remove " + file.name}
                disabled={busy}
                onClick={remove}
            >
                <X size={13} />
            </button>
        </li>
    )
}
