import { useMutation } from "@tanstack/react-query"
import { useEffect, useState } from "react"
import { wikiApi } from "../../../shared/api/hooks/wiki"
import { keepDraft } from "../../../shared/lib/drafts"
import { statusOf } from "../statusOf"
import { saveWithFiles } from "../../../shared/editor/unavailableFiles"
import type { Draft, WikiPage } from "../types"

/** A page written alone: its title and text kept in this browser, and publishing it. */
export function useWikiDraft({
    draftKey,
    start,
    published,
    done,
}: {
    draftKey: string
    start: Draft
    published?: WikiPage
    done: (id: string) => Promise<void>
}) {
    const [title, setTitle] = useState(start.title)
    const [body, setBody] = useState(start.body)
    const [revision, setRevision] = useState(start.revision)
    const [conflict, setConflict] = useState(false)
    /** The published text that this one has to be put together with. */
    const [theirs, setTheirs] = useState<WikiPage>()
    const [merged, setMerged] = useState(0)
    const changed = title !== (published?.title ?? "") || body !== (published?.body ?? "")
    useEffect(() => {
        keepDraft(draftKey, changed ? { ...start, title, body, revision } : undefined)
    }, [title, body, revision, changed, draftKey, start])
    const verb = start.private ? "save" : "publish"
    const publish = useMutation({
        mutationFn: async () => {
            const page = {
                title,
                body,
                revision,
                parentId: start.parentId,
                private: start.private,
            }
            if (!(await saveWithFiles(body, { page: start.id || undefined }))) return null
            let status = 200
            try {
                return start.id
                    ? await wikiApi.updateWikiPage({ page: start.id, body: page })
                    : await wikiApi.createWikiPage({ body: page })
            } catch (problem) {
                status = statusOf(problem)
                if (status === 409)
                    throw new Error("Someone else published this page while you were writing.", {
                        cause: problem,
                    })
                if (status === 404 && start.id)
                    throw new Error(
                        "This page was deleted, or someone made it private. Your draft is still here. If it was deleted, restore it under Deleted pages and " +
                            verb +
                            " again.",
                        { cause: problem },
                    )
                throw new Error(
                    "Could not " +
                        verb +
                        ". Your draft is still here. Check your connection and the page title.",
                    { cause: problem },
                )
            } finally {
                setConflict(status === 409)
            }
        },
        onSuccess: async (saved) => {
            if (!saved) return
            keepDraft(draftKey)
            await done(saved.id)
        },
    })
    return {
        title,
        setTitle,
        body,
        setBody,
        revision,
        changed,
        conflict,
        theirs,
        merged,
        publish,
        /** Opens the published text beside this one. */
        async compare() {
            const page = await wikiApi.wikiPage({ page: start.id! }).catch(() => null)
            if (page) setTheirs(page)
        },
        stopComparing: () => setTheirs(undefined),
        /** Takes the text put together from both, to publish over the newest one. */
        merge(text: string, over: number) {
            setBody(text)
            setRevision(over)
            setTheirs(undefined)
            setConflict(false)
            publish.reset()
            setMerged((n) => n + 1)
        },
    }
}

export type WikiDraftState = ReturnType<typeof useWikiDraft>
