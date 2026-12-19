import { Button, cn } from "@kam/ui"
import { useState } from "react"
import { TextEditor } from "../../../../shared/editor/TextEditor"
import type { LiveDraft } from "../../../../shared/editor/together/liveDraft"
import { dateText, fullText } from "../../../../shared/lib/dates"
import { usePilotWriter } from "../../../pilot/PilotWriter"
import { useTogether } from "../../hooks/useTogether"
import { content } from "../../styles"
import { wikiLimit } from "../../types"
import { MergePublished } from "../MergePublished"
import { sendOnCtrlEnter, TitleField } from "../TitleField"
import type { TogetherProps } from "."
import { fill } from "./fill"
import { TogetherBar } from "./TogetherBar"

const notice = cn("mb-4 rounded-lg border border-line p-3 text-sm")

/** A page that several people write in at once, published for all of them. */
export function TogetherForm({
    url,
    page,
    at,
    upload,
    files,
    close,
    published,
    live,
}: TogetherProps & { live: LiveDraft }) {
    const together = useTogether({ url, live, close, published })
    const { state, title, publish, discard, outside, merging, setMerging } = together
    const assist = usePilotWriter(title, page.id)
    const [busy, setBusy] = useState(false)
    const [length, setLength] = useState(page.body.length)
    const tooLong = length > wikiLimit
    if (state.status === "gone" || state.status === "closed")
        return (
            <div className="mb-6 rounded-lg border border-line p-4">
                <p role="alert">
                    {state.status === "gone"
                        ? "Someone discarded this draft."
                        : "This page was deleted, or you can’t write in it any more."}
                </p>
                <Button type="button" size="sm" className="mt-3" onClick={close}>
                    Back to the page
                </Button>
            </div>
        )
    const failed = publish.error ?? discard.error
    return (
        // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- Ctrl+Enter in any field sends the form
        <form
            onSubmit={(event) => {
                event.preventDefault()
                if (!busy && !tooLong && !outside && title.trim() && !publish.isPending)
                    publish.mutate(undefined)
            }}
            onKeyDown={sendOnCtrlEnter}
        >
            <TogetherBar
                together={together}
                tooLong={tooLong}
                busy={busy}
                personal={page.private}
                close={close}
            />
            {outside && !merging && (
                <div className={notice}>
                    <p role="alert">
                        This page was published another way since this draft started.
                    </p>
                    <Button
                        type="button"
                        size="sm"
                        className="mt-2"
                        onClick={() => setMerging(true)}
                    >
                        See both texts
                    </Button>
                </div>
            )}
            {outside && merging && (
                <MergePublished
                    url={url}
                    from={state.revision}
                    to={state.pageRevision}
                    mine={together.textNow()}
                    busy={publish.isPending}
                    cancel={() => setMerging(false)}
                    done={(body, revision) => {
                        fill(live.doc, title, body)
                        publish.mutate({ title, body, revision })
                    }}
                />
            )}
            {failed && !outside && (
                <p role="alert" className={notice}>
                    {failed.message}
                </p>
            )}
            <TitleField value={title} change={together.setTitle} autoFocus={!at} />
            <p className="mb-8 text-xs text-muted">
                Edited by {page.editor} ·{" "}
                <time dateTime={page.updatedAt} title={fullText(page.updatedAt)}>
                    {dateText(page.updatedAt)}
                </time>
            </p>
            <div className={content}>
                <TextEditor
                    inline
                    live={live}
                    name="body"
                    label="Page content"
                    limit={wikiLimit}
                    at={at}
                    upload={upload}
                    files={files}
                    assist={assist}
                    onChange={(text, uploading) => {
                        setLength(text.length)
                        setBusy(uploading)
                    }}
                />
            </div>
        </form>
    )
}
