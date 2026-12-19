import { Button } from "@kam/ui"
import { confirm } from "../../../../shared/lib/confirm"
import { needsMarkdown } from "../../../../shared/editor/TextEditor"
import { keepDraft } from "../../../../shared/lib/drafts"
import type { WikiDraftState } from "../../hooks/useWikiDraft"
import { draftBar } from "../../styles"
import { wikiLimit } from "../../types"

/** What the draft is, in a few words. */
function words(draft: WikiDraftState, tooLong: boolean, busy: boolean, isNew: boolean) {
    if (tooLong) return "Shorten the page to " + wikiLimit.toLocaleString() + " characters."
    if (busy) return "Uploading a file…"
    if (draft.changed) return "Draft, only in this browser"
    return isNew ? "New page" : "No changes yet"
}

/** The bar over a page written alone: what it is, Markdown, discarding it and publishing it. */
export function DraftBar({
    draft,
    draftKey,
    raw,
    setRaw,
    tooLong,
    busy,
    isNew,
    personal,
    close,
}: {
    draft: WikiDraftState
    draftKey: string
    raw: boolean
    setRaw: (raw: boolean) => void
    tooLong: boolean
    busy: boolean
    isNew: boolean
    personal?: boolean
    close: () => void
}) {
    const { publish, changed, title, body } = draft
    const onlyMarkdown = raw && needsMarkdown(body)
    const leave = () => {
        keepDraft(draftKey)
        close()
    }
    return (
        <div className={draftBar}>
            <small role="status">{words(draft, tooLong, busy, isNew)}</small>
            <Button
                type="button"
                variant="outline"
                size="sm"
                aria-pressed={raw}
                disabled={busy || onlyMarkdown}
                title={
                    onlyMarkdown ? "This page has parts that only Markdown can hold." : undefined
                }
                onClick={() => setRaw(!raw)}
            >
                Markdown
            </Button>
            <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={publish.isPending}
                onClick={() => {
                    if (!changed) return leave()
                    confirm(
                        { title: "Discard this draft?", action: "Discard", danger: true },
                        leave,
                    )
                }}
            >
                {changed ? "Discard" : "Cancel"}
            </Button>
            <Button
                type="submit"
                size="sm"
                disabled={publish.isPending || busy || tooLong || !title.trim()}
            >
                {/* A private page is only saved: nobody else will see it. */}
                {personal ? "Save" : "Publish"}
            </Button>
        </div>
    )
}
