import { useRef, useState } from "react"
import type { AttachedFile } from "../lib/outbox"
import { uploadFile } from "./uploadFile"

const maxFiles = 20

/**
 * The files attached below a form's text. Each goes to kam as the item's draft as soon as it is picked, as a pasted
 * image does, so the copy of the draft that this browser keeps can name it and a reload gives it back. Sending
 * uploads what did not get there yet.
 */
export function useAttachedFiles({
    itemURL,
    existing,
    restored,
    changed,
}: {
    itemURL: string
    /** How many files the text has already, which count towards the most it may have. */
    existing: number
    restored: AttachedFile[]
    /** Runs with the files as they change, also when an upload ends, until the text is sent. */
    changed: (files: AttachedFile[]) => void
}) {
    const room = maxFiles - existing
    const [files, setFiles] = useState(restored)
    const [notice, setNotice] = useState("")
    const now = useRef(files)
    const uploads = useRef(new Map<File, Promise<string>>())
    // Once the text is on its way, an upload that ends late must not bring back the draft.
    const sending = useRef(false)
    const set = (next: AttachedFile[]) => {
        now.current = next
        setFiles(next)
        if (!sending.current) changed(next)
    }
    const upload = (file: File) => {
        const known = uploads.current.get(file)
        if (known) return known
        const going = uploadFile(itemURL, file, { draft: "true" })
        uploads.current.set(file, going)
        going.then(
            (id) => set(now.current.map((one) => (one.file === file ? { ...one, id } : one))),
            // Whoever waits for it shows the error; the next try uploads again.
            () => uploads.current.delete(file),
        )
        return going
    }
    return {
        files,
        notice,
        add(batch: Iterable<File | AttachedFile>) {
            const next = [...now.current]
            for (const one of batch)
                next.push(one instanceof File ? { name: one.name, file: one } : one)
            setNotice(next.length > room ? "You can attach up to " + maxFiles + " files here." : "")
            set(next.slice(0, room))
            for (const { file, id } of next.slice(0, room))
                if (file && !id)
                    // Sending tries it again and says why when that fails too.
                    upload(file).catch(() => {})
        },
        remove: (one: AttachedFile) => set(now.current.filter((other) => other !== one)),
        /** The ids of all the files, uploading what is not there yet; `sent` counts them. */
        async ids(sent: (count: number) => void) {
            const ids: string[] = []
            for (const [index, one] of now.current.entries()) {
                ids.push(one.id ?? (await upload(one.file!)))
                sent(index + 1)
            }
            return ids
        },
        /** While the text is being sent, changes are not kept in the draft. */
        setSending: (on: boolean) => void (sending.current = on),
    }
}
