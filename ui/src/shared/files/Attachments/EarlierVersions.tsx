import { Download, Trash2 } from "@kam/ui/icons"
import { dateText } from "../../lib/dates"
import { bytes, lost, type Attachment } from "./kinds"
import { DownloadTool, Tool } from "./Tool"

/** The older versions of a file, folded under its newest one. */
export function EarlierVersions({
    files,
    base,
    canEdit,
    busy,
    onOpen,
    onRemove,
}: {
    files: Attachment[]
    base: string
    canEdit: boolean
    busy: boolean
    onOpen: (file: Attachment) => void
    onRemove: (file: Attachment) => void
}) {
    return (
        <details className="pb-2 pl-3 text-xs">
            <summary className="cursor-pointer py-1 text-muted-foreground">
                {files.length === 1 ? "1 earlier version" : files.length + " earlier versions"}
            </summary>
            <ul>
                {files.map((file) => {
                    const name = "version " + file.version + " of " + file.fileName
                    const about = [
                        dateText(file.createdAt),
                        file.uploader,
                        file.missing ? lost : bytes(file.sizeBytes),
                    ]
                    return (
                        <li key={file.id} className="flex items-center gap-2 py-0.5">
                            <button
                                type="button"
                                className="min-w-0 flex-1 truncate text-left hover:underline"
                                aria-label={"Preview " + name}
                                onClick={() => onOpen(file)}
                            >
                                <b>Version {file.version}</b>
                                <span className="text-muted-foreground">
                                    {" · " + about.join(" · ")}
                                </span>
                            </button>
                            <DownloadTool
                                name={"Download " + name}
                                href={base + file.id}
                                fileName={file.fileName}
                            >
                                <Download />
                            </DownloadTool>
                            {canEdit && (
                                <Tool
                                    name={"Remove " + name}
                                    tip="Remove"
                                    disabled={busy}
                                    onClick={() => onRemove(file)}
                                >
                                    <Trash2 />
                                </Tool>
                            )}
                        </li>
                    )
                })}
            </ul>
        </details>
    )
}
