import { productName } from "../../../../shared/lib/product"
import { Button } from "@kam/ui"
import { useState } from "react"
import type { Spot } from "../../../../shared/editor/EditorTools"
import { needsMarkdown, TextEditor } from "../../../../shared/editor/TextEditor"
import { dateText } from "../../../../shared/lib/dates"
import { usePilotWriter } from "../../../pilot/usePilotWriter"
import { useWikiDraft } from "../../hooks/useWikiDraft"
import { content } from "../../styles"
import { wikiLimit, type Draft, type WikiPage } from "../../types"
import { MergePublished } from "../MergePublished"
import { sendOnCtrlEnter, TitleField } from "../TitleField"
import { DraftBar } from "./DraftBar"

function about(start: Draft, published?: WikiPage) {
    if (published) return "Edited by " + published.editor + " · " + dateText(published.updatedAt)
    if (start.private) return "Only you can see this page"
    return `Visible to everyone in this ${productName} once you publish it`
}

export function WikiDraft({
    base,
    draftKey,
    start,
    published,
    at,
    markdown = false,
    upload,
    files,
    close,
    done,
}: {
    base: string
    draftKey: string
    start: Draft
    published?: WikiPage
    at?: Spot
    markdown?: boolean
    upload?: (file: File, replaces?: string) => Promise<string>
    files?: { id: string; fileName: string }[]
    close: () => void
    done: (id: string) => Promise<void>
}) {
    const draft = useWikiDraft({ draftKey, start, published, done })
    const { title, body, publish, theirs } = draft
    const assist = usePilotWriter(title, published?.id)
    const [busy, setBusy] = useState(false)
    const [raw, setRaw] = useState(markdown || needsMarkdown(start.body))
    // Once someone switched between Markdown and the editor, the spot to start at is gone.
    const [toggled, setToggled] = useState(raw)
    const tooLong = body.length > wikiLimit
    return (
        // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- Ctrl+Enter in any field sends the form
        <form
            onSubmit={(event) => {
                event.preventDefault()
                if (!busy && !tooLong && title.trim() && !publish.isPending) publish.mutate()
            }}
            onKeyDown={sendOnCtrlEnter}
        >
            <DraftBar
                draft={draft}
                draftKey={draftKey}
                raw={raw}
                setRaw={(next) => {
                    setRaw(next)
                    setToggled(true)
                }}
                tooLong={tooLong}
                busy={busy}
                isNew={!published}
                personal={start.private}
                close={close}
            />
            {theirs && (
                <MergePublished
                    url={base + "/" + start.id}
                    from={draft.revision!}
                    to={theirs.revision}
                    mine={body}
                    busy={publish.isPending}
                    cancel={draft.stopComparing}
                    done={draft.merge}
                />
            )}
            {publish.error && !theirs && (
                <div className="mb-4 rounded-lg border border-line p-3 text-sm">
                    <p role="alert">{publish.error.message}</p>
                    {draft.conflict && (
                        <div className="mt-2 flex flex-wrap gap-2">
                            <Button type="button" size="sm" onClick={() => void draft.compare()}>
                                See both texts
                            </Button>
                            <Button type="button" variant="outline" size="sm" onClick={close}>
                                Keep my draft and see their page
                            </Button>
                        </div>
                    )}
                </div>
            )}
            <TitleField value={title} change={draft.setTitle} autoFocus={!at && !markdown} />
            <p className="mb-8 text-xs text-ink-faint">{about(start, published)}</p>
            <div className={content}>
                <TextEditor
                    key={String(raw) + draft.merged}
                    inline={!raw}
                    markdown={raw}
                    name="body"
                    label="Page content"
                    limit={wikiLimit}
                    defaultValue={body}
                    rows={16}
                    at={toggled ? undefined : at}
                    autoFocus={raw}
                    upload={upload}
                    files={files}
                    assist={raw ? undefined : assist}
                    onChange={(text, uploading) => {
                        draft.setBody(text)
                        setBusy(uploading)
                    }}
                />
            </div>
        </form>
    )
}
