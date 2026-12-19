import { useEffect, useEffectEvent, useState } from "react"
import * as Y from "yjs"
import { LoadingRows } from "../../../../shared/components/Loading"
import type { Spot } from "../../../../shared/editor/EditorTools"
import { LiveDraft } from "../../../../shared/editor/together/liveDraft"
import type { WikiPage } from "../../types"
import { fill } from "./fill"
import { TogetherForm } from "./TogetherForm"

export type TogetherProps = {
    /** The address of the page. */
    url: string
    page: WikiPage
    at?: Spot
    upload?: (file: File, replaces?: string) => Promise<string>
    files?: { id: string; fileName: string }[]
    /** Stops writing. The draft stays for everyone when it says something new. */
    close: () => void
    /** The page has a new text. */
    published: () => Promise<void>
    /** Writing together does not work now, so this person writes alone. */
    alone: () => void
}

/** Opens the draft of a page that everyone with access writes in together. */
export function WikiTogether(props: TogetherProps) {
    const [live, setLive] = useState<LiveDraft>()
    const { url, page, alone } = props
    // The draft starts from the page as it was when it opened.
    const first = useEffectEvent(() => {
        const doc = new Y.Doc()
        fill(doc, page.title, page.body)
        return { doc, revision: page.revision }
    })
    const failed = useEffectEvent(alone)
    useEffect(() => {
        let opened: LiveDraft | undefined
        let left = false
        LiveDraft.open(url + "/draft", first)
            .then((draft) => {
                opened = draft
                if (left) draft.close()
                else setLive(draft)
            })
            // Writing alone is what is left when the shared draft can't be opened.
            .catch(() => !left && failed())
        return () => {
            left = true
            opened?.close()
        }
    }, [url])
    if (!live) return <LoadingRows label="Opening the page for writing" rows={6} />
    return <TogetherForm {...props} live={live} />
}
