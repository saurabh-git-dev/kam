import { useEffect, useEffectEvent, useRef, useState } from "react"
import { keepDraft } from "../../../../shared/lib/drafts"
import { Conflict, saveDescription } from "./save"

export type Draft = { text: string; was: string }

/** Saves the description while it is typed: a second after the last key, on leaving, and on closing. */
export function useWriting({
    itemURL,
    text,
    draft,
    draftKey,
    saved,
    status,
    done,
}: {
    itemURL: string
    text: string
    draft?: Draft
    draftKey: string
    saved: (text: string) => void
    status: (text: string) => void
    done: () => void
}) {
    const root = useRef<HTMLDivElement>(null)
    const [version, setVersion] = useState({ text: draft?.text ?? text, key: 0 })
    const [theirs, setTheirs] = useState<string>()
    const [problem, setProblem] = useState("")
    // Typing goes on while a save is under way, so what matters is read when it is needed.
    const now = useRef({
        text: draft?.text ?? text,
        was: draft?.was ?? text,
        busy: false,
        leaving: false,
        conflict: false,
        gone: false,
        timer: 0,
        job: undefined as Promise<boolean> | undefined,
    }).current

    function save(): Promise<boolean> {
        clearTimeout(now.timer)
        if (now.job) return now.job.then((ok) => ok && save())
        if (now.text === now.was) {
            keepDraft(draftKey)
            return Promise.resolve(true)
        }
        if (now.conflict) return Promise.resolve(false)
        const next = now.text
        if ([...next].length > 10_000) {
            setProblem("Not saved. Shorten the text to 10,000 characters.")
            return Promise.resolve(false)
        }
        status("Saving…")
        now.job = saveDescription(itemURL, next, now.was)
            .then(() => {
                now.was = next
                keepDraft(draftKey, now.text === next ? undefined : { text: now.text, was: next })
                setProblem("")
                status("Saved")
                saved(next)
                return true
            })
            .catch((failure: Error) => {
                status("")
                if (failure instanceof Conflict) {
                    now.conflict = true
                    setTheirs(failure.current)
                } else {
                    setProblem(failure.message)
                    if (!now.gone) now.timer = window.setTimeout(save, 10_000)
                }
                return false
            })
            .finally(() => {
                now.job = undefined
            })
        return now.job
    }

    async function leave() {
        // A file that is still on its way needs the editor to stay.
        now.leaving = now.busy
        if (now.busy) return
        const ok = await save()
        if (ok && !now.gone && !root.current?.contains(document.activeElement)) done()
    }

    // A kept draft is saved at once; whatever is typed is saved when the editor goes.
    const open = useEffectEvent(() => {
        now.gone = false
        if (draft) void save()
    })
    const close = useEffectEvent(() => {
        now.gone = true
        void save()
    })
    useEffect(() => {
        open()
        return close
    }, [])

    return {
        root,
        version,
        theirs,
        problem,
        save,
        /** Keeps this text over theirs, or takes theirs. */
        settle(keep: boolean) {
            now.was = theirs!
            now.conflict = false
            setTheirs(undefined)
            if (!keep) {
                now.text = now.was
                saved(now.was)
                setVersion({ text: now.was, key: version.key + 1 })
            }
            void save()
        },
        blur() {
            setTimeout(() => {
                if (now.gone || root.current?.contains(document.activeElement)) return
                // Choosing a file or another window takes the focus too, and then it comes back.
                if (document.hasFocus()) void leave()
                else void save()
            })
        },
        change(next: string, busy: boolean) {
            now.text = next
            now.busy = busy
            clearTimeout(now.timer)
            if (next !== now.was) {
                keepDraft(draftKey, { text: next, was: now.was })
                now.timer = window.setTimeout(save, 1000)
            }
            if (now.leaving && !busy) void leave()
        },
    }
}
