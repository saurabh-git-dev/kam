import { Button } from "@kam/ui"
import { Check, History, X } from "@kam/ui/icons"
import { createPortal } from "react-dom"
import { Tool } from "../../../../shared/files/Attachments/Tool"
import type { Attachment } from "../../../../shared/files/Attachments"
import type { Spot } from "../../../../shared/editor/EditorTools"
import { uploadFile } from "../../../../shared/editor/FileForm"
import { Markdown } from "../../../../shared/editor/Markdown"
import type { Mentionable } from "../../../../shared/editor/Mentions"
import { TextEditor } from "../../../../shared/editor/TextEditor"
import { useWriting, type Draft } from "./useWriting"

/** The description in its editor, kept as a draft until Save. Ctrl+Enter saves; Escape leaves it if nothing changed. */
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
    versions,
    top,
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
    /** Opens the saved versions. */
    versions: () => void
    /** The header row, where the buttons show too. */
    top: HTMLElement | null
}) {
    const writing = useWriting({ itemURL, text, draft, draftKey, saved, done })
    const { version, theirs, problem, changed } = writing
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
                upload={
                    canAttach ? (file) => uploadFile(itemURL, file, { draft: "true" }) : undefined
                }
                files={files}
                onChange={writing.change}
            />
            {problem && (
                <p role="alert" className="mt-2 text-sm">
                    {problem}
                </p>
            )}
            {top && createPortal(<Actions writing={writing} versions={versions} small />, top)}
            <div className="mt-2 flex flex-wrap items-center gap-2">
                <Actions writing={writing} versions={versions} />
                {changed && (
                    <small className="text-muted" role="status">
                        Draft kept in this browser
                    </small>
                )}
            </div>
        </div>
    )
}

/** Save, Cancel or Discard draft, and See revisions. `small` ones become icons when the pane is narrow. */
function Actions({
    writing,
    versions,
    small = false,
}: {
    writing: ReturnType<typeof useWriting>
    versions: () => void
    small?: boolean
}) {
    const { changed, saving } = writing
    const save = saving ? "Saving…" : "Save"
    const leave = changed ? "Discard draft" : "Cancel"
    const words = small ? "@max-[479px]:hidden" : ""
    return (
        <>
            <Button
                size="sm"
                className={words}
                disabled={!changed || saving}
                onClick={() => void writing.save()}
            >
                {save}
            </Button>
            <Button
                size="sm"
                variant="outline"
                className={words}
                disabled={saving}
                onClick={writing.discard}
            >
                {leave}
            </Button>
            <Button size="sm" variant="ghost" className={words} onClick={versions}>
                See revisions
            </Button>
            {small && (
                <span className="hidden items-center @max-[479px]:flex">
                    <Tool
                        name={save}
                        disabled={!changed || saving}
                        onClick={() => void writing.save()}
                    >
                        <Check />
                    </Tool>
                    <Tool name={leave} disabled={saving} onClick={writing.discard}>
                        <X />
                    </Tool>
                    <Tool name="See revisions" onClick={versions}>
                        <History />
                    </Tool>
                </span>
            )}
        </>
    )
}
