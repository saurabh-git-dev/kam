import { useRef } from "react"
import type { TextImage } from "../lib/outbox"
import { filesShown } from "./filesText"
import { uploadDraft } from "./uploadFile"

/** The images pasted into a text. kam has them at once; the copies are for sending the text later. */
export function usePastedImages() {
    const images = useRef(new Map<string, File>())
    return {
        upload: async (file: File) => {
            const id = await uploadDraft(file)
            images.current.set(id, file)
            return id
        },
        add: (more: TextImage[]) => {
            for (const { id, file } of more) images.current.set(id, file)
        },
        shownIn: (text: string): TextImage[] =>
            filesShown(text).flatMap((id) => {
                const file = images.current.get(id)
                return file ? [{ id, file }] : []
            }),
    }
}
