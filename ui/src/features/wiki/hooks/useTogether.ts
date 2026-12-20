import { useMutation } from "@tanstack/react-query"
import { useEffect, useEffectEvent, useRef, useState, useSyncExternalStore } from "react"
import { wikiApi, wikiPageAt } from "../../../shared/api/hooks/wiki"
import { markdown } from "../../../shared/editor/Markdown"
import type { LiveDraft } from "../../../shared/editor/together/liveDraft"
import { schema } from "../components/Together/fill"
import { statusOf } from "../statusOf"
import { saveWithFiles } from "../../../shared/editor/unavailableFiles"
import { productName } from "../../../shared/lib/product"

type Merged = { title: string; body: string; revision: number }

/** The shared draft of a page: its state and title, and publishing or discarding it for everyone. */
export function useTogether({
    url,
    live,
    close,
    published,
}: {
    url: string
    live: LiveDraft
    close: () => void
    published: () => Promise<void>
}) {
    const state = useSyncExternalStore(live.subscribe, live.snapshot)
    const shared = live.doc.getMap<string>("page")
    const title = useSyncExternalStore(
        (changed) => {
            shared.observe(changed)
            return () => shared.unobserve(changed)
        },
        () => shared.get("title") ?? "",
    )
    const [merging, setMerging] = useState(false)
    // The same way as the editor shows it.
    const textNow = () => markdown.serialize(live.json(schema())).trimEnd()
    // Someone else of this draft published it.
    const seen = useRef(state.revision)
    const reread = useEffectEvent(() => void published())
    useEffect(() => {
        if (state.revision === seen.current) return
        seen.current = state.revision
        reread()
    }, [state.revision])
    const publish = useMutation({
        mutationFn: async (merged?: Merged) => {
            if (!(await live.flush()))
                throw new Error(
                    `Could not reach ${productName}. Your text is still here. Check your connection and try again.`,
                )
            const text = merged?.body ?? textNow()
            if (!(await saveWithFiles(text, { page: wikiPageAt(url) }))) return false
            const body = {
                title: merged?.title ?? title,
                body: text,
                revision: merged?.revision ?? live.state.revision,
                draft: live.draft,
                step: live.last,
            }
            const status = await wikiApi
                .updateWikiPage({ page: wikiPageAt(url), body })
                .then(() => 200, statusOf)
            if (status === 409) {
                await live.sync()
                throw new Error("Someone published this page another way while you were writing.")
            }
            if (status !== 200)
                throw new Error("Could not publish. Your draft is still here. Check your access.")
            await live.sync()
            return true
        },
        onSuccess: async (went) => {
            if (!went) return
            setMerging(false)
            await published()
            if (!live.state.people.length) close()
        },
    })
    const discard = useMutation({
        mutationFn: async () => {
            const status = await wikiApi
                .discardWikiDraft({ page: wikiPageAt(url), body: { draft: live.draft } })
                .then(() => 200, statusOf)
            // A draft that is gone already is fine.
            if (status !== 200 && status !== 404) throw new Error("Could not discard the draft.")
        },
        onSuccess: async () => {
            close()
            await published()
        },
    })
    return {
        state,
        title,
        setTitle: (text: string) => shared.set("title", text),
        textNow,
        merging,
        setMerging,
        publish,
        discard,
        /** The page was published another way since this draft started. */
        outside: state.pageRevision > state.revision,
    }
}

export type Together = ReturnType<typeof useTogether>
