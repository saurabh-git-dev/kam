import { Button } from "@kam/ui"
import type { Attachment } from "../../../../shared/files/Attachments"
import type { Spot } from "../../../../shared/editor/EditorTools"
import { uploadDraft } from "../../../../shared/editor/uploadFile"
import { Markdown } from "../../../../shared/editor/Markdown"
import type { Mentionable } from "../../../../shared/editor/Mentions"
import { TextEditor } from "../../../../shared/editor/LazyTextEditor"
import { useWriting, type Draft } from "./useWriting"

export function Writing({
    itemURL,
    text,
    canAttach,
    people,
    files,
    saved,
    at,
    draft,
    draftKey,
    done,
}: {
    itemURL: string
    text: string
    canAttach: boolean
    people: Mentionable[]
    files?: Attachment[]
    saved: (text: string) => void
    at?: Spot
    draft?: Draft
    draftKey: string
    done: () => void
}) {
    const writing = useWriting({ itemURL, text, draft, draftKey, saved, done })
    const { version, theirs, problem, changed, saving } = writing
    return (
        // oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- Escape and Ctrl+Enter from the editor inside
        <div
            onKeyDown={(event) => {
                const send = event.key === "Enter" && (event.ctrlKey || event.metaKey)
                if (event.key !== "Escape" && !send) return
                event.preventDefault()
                event.stopPropagation()
                if (send) void writing.save()
                else if (!changed) writing.discard()
                else if (document.activeElement instanceof HTMLElement)
                    document.activeElement.blur()
            }}
        >
            {theirs !== undefined && (
                <div className="mb-3 rounded-lg border border-line p-3 text-sm">
                    <p role="alert">
                        Someone else changed this description while you were writing. Your text is
                        not saved yet.
                    </p>
                    <details className="my-2">
                        <summary>See their text</summary>
                        <div className="mt-2 max-h-60 overflow-auto">
                            <Markdown text={theirs} />
                        </div>
                    </details>
                    <div className="flex flex-wrap gap-2">
                        <Button onClick={() => writing.settle(true)}>Keep my text</Button>
                        <Button variant="outline" onClick={() => writing.settle(false)}>
                            Use their text
                        </Button>
                    </div>
                </div>
            )}
            <TextEditor
                key={version.key}
                inline
                label="Description"
                name="description"
                defaultValue={version.text}
                autoFocus={!draft}
                at={version.key ? undefined : at}
                people={people}
                upload={canAttach ? uploadDraft : undefined}
                files={files}
                onChange={writing.change}
            />
            {problem && (
                <p role="alert" className="mt-2 text-sm">
                    {problem}
                </p>
            )}
            <div className="mt-3 flex flex-wrap items-center justify-end gap-2">
                {changed && (
                    <small className="mr-auto text-ink-faint" role="status">
                        Draft kept in this browser
                    </small>
                )}
                <Button variant="secondary" disabled={saving} onClick={writing.discard}>
                    {changed ? "Discard draft" : "Cancel"}
                </Button>
                <Button disabled={!changed || saving} onClick={() => void writing.save()}>
                    {saving ? "Saving…" : "Save"}
                </Button>
            </div>
        </div>
    )
}
