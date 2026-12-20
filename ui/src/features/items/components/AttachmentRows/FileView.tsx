import { Viewer } from "../../../../shared/files/Attachments"
import type { Attachment } from "../../../../shared/files/Attachments/kinds"

/** The file being looked at, among `files`, in kam's file view; nothing while `viewing` is empty. */
export function FileView({
    files,
    base,
    viewing,
    setViewing,
}: {
    files: Attachment[]
    base: string
    viewing: string
    setViewing: (id: string) => void
}) {
    const index = files.findIndex((file) => file.id === viewing)
    if (index < 0) return null
    return (
        <Viewer
            key={viewing}
            file={files[index]}
            src={base + viewing}
            count={files.length}
            index={index}
            meta=""
            report={() => undefined}
            move={(step) => setViewing(files[(index + step + files.length) % files.length].id)}
            close={() => setViewing("")}
        />
    )
}
