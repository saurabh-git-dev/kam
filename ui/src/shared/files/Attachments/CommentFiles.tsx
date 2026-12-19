import { useState } from "react"
import type { Attachment } from "./kinds"
import { Thumb } from "./Thumb"
import { Viewer } from "./Viewer"

/** The files of a comment, as small tiles that open the preview. */
export function CommentFiles({ files, base }: { files: Attachment[]; base: string }) {
    const [viewer, setViewer] = useState("")
    const [meta, setMeta] = useState("")
    const index = files.findIndex((f) => f.id === viewer)
    function show(id: string) {
        setMeta("")
        setViewer(id)
    }
    if (!files.length) return null
    return (
        <div className="mt-2 flex flex-wrap gap-2 text-[13px]">
            {files.map((f) => (
                <button
                    key={f.id}
                    type="button"
                    title={f.fileName}
                    aria-label={"Preview " + f.fileName}
                    className="block w-33 overflow-hidden rounded-lg border text-left hover:border-(--link)"
                    onClick={() => show(f.id)}
                >
                    <Thumb file={f} src={base + f.id} report={() => {}} layout="grid" />
                    <span className="block truncate px-2 py-1 text-xs">{f.fileName}</span>
                </button>
            ))}
            {index >= 0 && (
                <Viewer
                    key={viewer}
                    file={files[index]}
                    src={base + viewer}
                    count={files.length}
                    index={index}
                    meta={meta}
                    report={setMeta}
                    move={(step) => show(files[(index + step + files.length) % files.length].id)}
                    close={() => setViewer("")}
                />
            )}
        </div>
    )
}
