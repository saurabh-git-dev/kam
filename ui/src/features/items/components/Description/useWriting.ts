import { useRef, useState } from "react"
import { keepDraft } from "../../../../shared/lib/drafts"
import { saveWithFiles } from "../../../../shared/editor/unavailableFiles"
import { Conflict, saveDescription } from "./save"

export type Draft = { text: string; was: string }

/** The description being written: a draft kept in this browser until the person saves it or lets it go. */
export function useWriting({
    itemURL,
    text,
    draft,
    draftKey,
    saved,
    done,
}: {
    itemURL: string
    text: string
    draft?: Draft
    draftKey: string
    saved: (text: string) => void
    done: () => void
}) {
    const [version, setVersion] = useState({ text: draft?.text ?? text, key: 0 })
    const [theirs, setTheirs] = useState<string>()
    const [problem, setProblem] = useState("")
    const [changed, setChanged] = useState(!!draft)
    const [saving, setSaving] = useState(false)
    // Typing goes on while the editor works, so what matters is read when it is needed.
    const now = useRef({ text: draft?.text ?? text, was: draft?.was ?? text, busy: false }).current

    async function save() {
        if (now.busy) return setProblem("Wait for the files to finish uploading.")
        if ([...now.text].length > 10_000)
            return setProblem("Not saved. Shorten the text to 10,000 characters.")
        const next = now.text
        setSaving(true)
        try {
            if (next !== now.was) {
                if (!(await saveWithFiles(next, { item: itemURL.split("/").at(-1) }))) return
                await saveDescription(itemURL, next, now.was)
            }
            keepDraft(draftKey)
            saved(next)
            done()
        } catch (failure) {
            if (failure instanceof Conflict) setTheirs(failure.current)
            else setProblem((failure as Error).message)
        } finally {
            setSaving(false)
        }
    }

    return {
        version,
        theirs,
        problem,
        changed,
        saving,
        save,
        /** Forgets the draft and shows the saved text again. */
        discard() {
            keepDraft(draftKey)
            done()
        },
        /** Keeps this text over theirs, or takes theirs. */
        settle(keep: boolean) {
            now.was = theirs!
            setTheirs(undefined)
            if (keep) return void save()
            now.text = now.was
            keepDraft(draftKey)
            saved(now.was)
            setChanged(false)
            setVersion({ text: now.was, key: version.key + 1 })
        },
        change(next: string, busy: boolean) {
            now.text = next
            now.busy = busy
            setProblem("")
            setChanged(next !== now.was)
            keepDraft(draftKey, next === now.was ? undefined : { text: next, was: now.was })
        },
    }
}
