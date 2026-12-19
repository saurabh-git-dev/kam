import { Button } from "@kam/ui"
import type { Attachment } from "../../../../shared/files/Attachments"
import type { Spot } from "../../../../shared/editor/EditorTools"
import { uploadFile } from "../../../../shared/editor/FileForm"
import { Markdown } from "../../../../shared/editor/Markdown"
import type { Mentionable } from "../../../../shared/editor/Mentions"
import { TextEditor } from "../../../../shared/editor/TextEditor"
import { useWriting, type Draft } from "./useWriting"

/** The description in its editor, saved while it is typed. Escape or Ctrl+Enter leaves it. */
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
    status,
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
    status: (text: string) => void
    done: () => void
}) {
    const writing = useWriting({ itemURL, text, draft, draftKey, saved, status, done })
    const { version, theirs, problem } = writing
    return (
        // oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- Escape and Ctrl+Enter from the editor inside
        <div
            ref={writing.root}
            onBlur={writing.blur}
            onKeyDown={(event) => {
                if (
                    event.key !== "Escape" &&
                    !(event.key === "Enter" && (event.ctrlKey || event.metaKey))
                )
                    return
                event.preventDefault()
                event.stopPropagation()
                if (document.activeElement instanceof HTMLElement) document.activeElement.blur()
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
                upload={
                    canAttach ? (file) => uploadFile(itemURL, file, { draft: "true" }) : undefined
                }
                files={files}
                onChange={writing.change}
            />
            {problem && (
                <p role="alert" className="mt-2 text-sm">
                    {problem}{" "}
                    <button type="button" className="underline" onClick={() => void writing.save()}>
                        Save now
                    </button>
                </p>
            )}
        </div>
    )
}
