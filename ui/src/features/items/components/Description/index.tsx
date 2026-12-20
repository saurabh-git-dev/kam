import { DropdownMenuItem } from "@kam/ui"
import { Paperclip } from "@kam/ui/icons"
import { useQueryClient } from "@tanstack/react-query"
import { useState, type KeyboardEvent } from "react"
import { authKeys } from "../../../../shared/api/hooks/auth"
import { EditableText, TextMenu } from "../../../../shared/editor/EditableText"
import type { Spot } from "../../../../shared/editor/EditorTools"
import { FileForm } from "../../../../shared/editor/FileForm"
import type { Mentionable } from "../../../../shared/editor/Mentions"
import { needsMarkdown } from "../../../../shared/editor/TextEditor"
import type { Attachment } from "../../../../shared/files/Attachments"
import { Tool } from "../../../../shared/files/Attachments/Tool"
import { readDraft } from "../../../../shared/lib/drafts"
import { saveDescription } from "./save"
import type { Draft } from "./useWriting"
import { DescriptionVersions } from "./Versions"
import { Writing } from "./Writing"

type Props = {
    itemURL: string
    text: string
    canEdit: boolean
    canAttach: boolean
    people: Mentionable[]
    files?: Attachment[]
    /** Called with text that kam has accepted. */
    saved: (text: string) => void
    refresh: () => Promise<void>
    /** Opens the dialog that adds files or a link to the item. */
    attach?: () => void
}

/** Escape leaves the text, not the item around it. */
function stopEscape(event: KeyboardEvent) {
    if (event.key !== "Escape" || event.defaultPrevented) return
    event.preventDefault()
    event.stopPropagation()
    if (document.activeElement instanceof HTMLElement) document.activeElement.blur()
}

/** The description, written in place and saved while typing. */
export function Description(props: Props) {
    const { itemURL, text, canEdit, canAttach, people, files, saved, refresh, attach } = props
    const me = useQueryClient().getQueryData<{ email: string }>(authKeys.me())?.email ?? ""
    const draftKey = me + ":" + itemURL
    const [draft, setDraft] = useState(() => {
        const kept = canEdit ? readDraft<Draft>(draftKey) : null
        // A newer one belongs to another tab that is still saving it.
        return kept && kept.text !== text && Date.now() - kept.at > 10_000 ? kept : undefined
    })
    // Markdown that was typed and not saved comes back for a few minutes, so closing the item does not lose it.
    const markdownDraft = draftKey + ":md"
    const [mode, setMode] = useState<"read" | "write" | "markdown">(() => {
        if (draft) return "write"
        return canEdit && readDraft(markdownDraft) ? "markdown" : "read"
    })
    const [at, setAt] = useState<Spot>()
    const [status, setStatus] = useState("")
    const [versions, setVersions] = useState(false)
    const start = canEdit
        ? (spot?: Spot) => {
              setAt(spot)
              setStatus("")
              setMode(needsMarkdown(text) ? "markdown" : "write")
          }
        : undefined
    const shown = {
        markdown: (
            // oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- keeps Escape in the editor inside from closing the panel
            <div onKeyDown={stopEscape}>
                <FileForm
                    itemURL={itemURL}
                    canAttach={canAttach}
                    available={files}
                    label="Description"
                    defaultValue={text}
                    rows={8}
                    autoFocus
                    markdown
                    people={people}
                    draft={markdownDraft}
                    submit="Save changes"
                    save={async (description, added) => {
                        // New files show up even if saving the text fails.
                        if (added.length) void refresh()
                        await saveDescription(itemURL, description, text)
                        saved(description)
                        void refresh()
                        setMode("read")
                    }}
                    cancel={() => setMode("read")}
                />
            </div>
        ),
        write: (
            <Writing
                {...props}
                at={at}
                draft={draft}
                draftKey={draftKey}
                status={setStatus}
                done={() => {
                    setDraft(undefined)
                    setMode("read")
                    void refresh()
                }}
            />
        ),
        read: <Reading text={text} start={start} />,
    }
    return (
        <section className="mt-3 border-t border-line pt-3">
            <h3 className="mb-1.5 flex items-center justify-between text-[15px] font-semibold">
                Description
                <span className="flex items-center gap-2">
                    <small className="font-normal text-muted" role="status">
                        {status}
                    </small>
                    {attach && (
                        <Tool name="Add a file or link" tip="Attach" onClick={attach}>
                            <Paperclip />
                        </Tool>
                    )}
                    {(text || canEdit) && mode !== "markdown" && (
                        <TextMenu
                            label="Description"
                            text={text}
                            edit={start && mode === "read" ? () => start() : undefined}
                            editMarkdown={canEdit ? () => setMode("markdown") : undefined}
                        >
                            <DropdownMenuItem onClick={() => setVersions(true)}>
                                Versions
                            </DropdownMenuItem>
                        </TextMenu>
                    )}
                </span>
            </h3>
            {shown[mode]}
            {versions && (
                <DescriptionVersions
                    itemURL={itemURL}
                    text={text}
                    canEdit={canEdit}
                    close={() => setVersions(false)}
                />
            )}
        </section>
    )
}

/** The saved description, or how to add one. */
function Reading({ text, start }: { text: string; start?: (spot?: Spot) => void }) {
    if (text) return <EditableText text={text} edit={start} />
    if (!start) return <p className="text-muted">No description</p>
    return (
        <button type="button" className="w-full text-left text-muted" onClick={() => start()}>
            Add a description…
        </button>
    )
}
