import { Download, Trash2 } from "@kam/ui/icons"
import { bytes, icons, kind, kindColors, lost, type Attachment } from "./kinds"
import { Thumb } from "./Thumb"
import { DownloadTool, Tool } from "./Tool"
import { cn } from "@kam/ui"

const buttons = {
    grid: cn("flex-col items-stretch rounded-[9px] border hover:border-(--link)"),
    list: cn("flex-row items-center py-0.75 pr-13.75 pl-0.5"),
}
const tools = {
    grid: cn(
        "top-1.25 opacity-0 group-focus-within/file:opacity-100 group-hover/file:opacity-100 [@media(hover:none)]:opacity-100",
    ),
    list: cn("top-3.5"),
}

/** One file in the list: its thumbnail, name and size, which open the preview, and its tools. */
export function FileCard({
    file,
    src,
    layout,
    meta,
    report,
    canEdit,
    busy,
    onOpen,
    onRemove,
}: {
    file: Attachment
    src: string
    layout: "grid" | "list"
    meta?: string
    report: (text: string) => void
    canEdit: boolean
    busy: boolean
    onOpen: () => void
    onRemove: () => void
}) {
    const type = kind(file)
    const Icon = icons[type]
    return (
        <div className="group/file relative min-w-0">
            <button
                type="button"
                onClick={onOpen}
                title={file.fileName}
                aria-label={"Preview " + file.fileName}
                className={"flex w-full overflow-hidden text-left " + buttons[layout]}
            >
                <Thumb file={file} src={src} report={report} layout={layout} />
                <span className="block min-w-0 p-2.25">
                    <strong className="flex items-center gap-1.25 text-xs font-[550]">
                        <Icon className={"size-3.75 flex-none " + (kindColors[type] ?? "")} />
                        <span className="block truncate">{file.fileName}</span>
                    </strong>
                    <small className="mt-0.75 block truncate text-[10.5px] text-muted-foreground">
                        {(file.version ?? 1) > 1 && "Version " + file.version + " · "}
                        {bytes(file.sizeBytes)}
                        {(file.missing || meta) && " · " + (file.missing ? lost : meta)}
                    </small>
                </span>
            </button>
            <div
                className={
                    "absolute right-1.25 flex rounded-md bg-background shadow-[0_1px_3px_#0001] " +
                    tools[layout]
                }
            >
                <DownloadTool
                    name={"Download " + file.fileName}
                    href={src}
                    fileName={file.fileName}
                >
                    <Download />
                </DownloadTool>
                {canEdit && (
                    <Tool
                        name={"Remove " + file.fileName}
                        tip="Remove"
                        disabled={busy}
                        onClick={onRemove}
                    >
                        <Trash2 />
                    </Tool>
                )}
            </div>
        </div>
    )
}
