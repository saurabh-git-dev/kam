import { Download, X } from "@kam/ui/icons"
import { fullText } from "../../lib/dates"
import { bytes, type Kind, type Shown } from "./kinds"
import { Tool } from "./Tool"

/** Everything known about a file, beside its preview. On a phone it lies over the preview. */
export function FileDetails({
    file,
    type,
    src,
    meta,
    onClose,
}: {
    file: Shown
    type: Kind
    src: string
    meta: string
    onClose: () => void
}) {
    const rows = [
        ["Name", file.fileName],
        ["Format", file.mediaType || type],
        ["Size", bytes(file.sizeBytes) + " (" + file.sizeBytes.toLocaleString() + " bytes)"],
        ["Media", meta],
        ["Uploaded by", file.uploader],
        ["Uploaded", fullText(file.createdAt)],
        ["Last modified", file.modifiedMs ? fullText(file.modifiedMs) : ""],
        ["SHA-256", file.sha256],
    ]
    return (
        <aside className="w-62 overflow-auto border-l bg-background p-4.5 max-[760px]:absolute max-[760px]:inset-y-0 max-[760px]:right-0">
            <h3 className="flex items-center justify-between text-sm font-semibold">
                File details
                <Tool name="Hide details" onClick={onClose}>
                    <X />
                </Tool>
            </h3>
            {rows.map(
                ([label, value]) =>
                    value && (
                        <div key={label} className="py-2.5 wrap-anywhere">
                            <small className="text-[11px] text-muted-foreground">{label}</small>
                            <p>{value}</p>
                        </div>
                    ),
            )}
            <a
                href={src}
                download={file.fileName}
                className="mt-3.75 inline-flex items-center gap-1.5 text-(--link) [&_svg]:size-3.75"
            >
                <Download /> Download file
            </a>
        </aside>
    )
}
