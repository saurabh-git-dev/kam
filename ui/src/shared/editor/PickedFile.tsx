import { useEffect, useState, type ReactNode } from "react"
import { File as FileIcon, X } from "@kam/ui/icons"

export const PickedFiles = ({ children }: { children: ReactNode }) => (
    <ul
        className="mt-2 flex flex-wrap gap-1.5 [&_img]:size-6 [&_img]:rounded-[3px] [&_img]:object-cover [&_li]:flex [&_li]:max-w-55 [&_li]:items-center [&_li]:gap-1.5 [&_li]:rounded-md [&_li]:border [&_li]:border-line [&_li]:px-1.5 [&_li]:py-0.75 [&_li]:text-xs [&_span]:truncate"
        aria-label="Attached files"
    >
        {children}
    </ul>
)

/** Without `remove` the file only shows. Without `file`, as after a reload, it shows by its name. */
export function PickedFile({
    name,
    file,
    busy = false,
    remove,
}: {
    name: string
    file?: File
    busy?: boolean
    remove?: () => void
}) {
    const [picture, setPicture] = useState("")
    useEffect(() => {
        if (!file?.type.startsWith("image/")) return
        const address = URL.createObjectURL(file)
        // oxlint-disable-next-line react/set-state-in-effect -- the address of a picked picture lives only until the file changes
        setPicture(address)
        return () => URL.revokeObjectURL(address)
    }, [file])
    return (
        <li title={name}>
            {picture ? (
                <img alt="" src={picture} onError={() => setPicture("")} />
            ) : (
                <FileIcon size={14} />
            )}
            <span>{name}</span>
            {remove && (
                <button
                    type="button"
                    aria-label={"Remove " + name}
                    disabled={busy}
                    onClick={remove}
                >
                    <X size={13} />
                </button>
            )}
        </li>
    )
}
