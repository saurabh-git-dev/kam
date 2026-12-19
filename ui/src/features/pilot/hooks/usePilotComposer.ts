import { useLayoutEffect, useState } from "react"
import { maxChatFiles } from "../../../shared/api/hooks/pilotFiles"
import { usePointing } from "../usePointing"

// What was typed and not sent, per chat, so it is still there after opening another chat and coming back.
const unsent = new Map<string, string>()

/** The text of the next question to Pilot, with # and @ to point to items, pages and people, and the files added to it. */
export function usePilotComposer(opened: string) {
    const [text, setText] = useState(() => unsent.get(opened) ?? "")
    const type = (next: string) => {
        setText(next)
        unsent.set(opened, next)
    }
    const [files, setFiles] = useState<File[]>([])
    const pointing = usePointing(text, type)
    const box = pointing.box
    // The box grows with the text, up to a limit.
    useLayoutEffect(() => {
        const node = box.current
        if (!node) return
        node.style.setProperty("height", "auto")
        node.style.setProperty("height", Math.min(node.scrollHeight + 2, 220) + "px")
    }, [text, box])
    return {
        text,
        type,
        pointing,
        files,
        add: (picked: File[]) => setFiles((now) => [...now, ...picked].slice(0, maxChatFiles)),
        drop: (file: File) => setFiles((now) => now.filter((one) => one !== file)),
        clear: () => {
            unsent.delete(opened)
            setText("")
            setFiles([])
        },
    }
}

export type PilotComposer = ReturnType<typeof usePilotComposer>
