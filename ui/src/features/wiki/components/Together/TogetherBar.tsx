import { Button } from "@kam/ui"
import { confirm } from "../../../../shared/lib/confirm"
import { Faces } from "../../../../shared/components/People"
import type { LiveState } from "../../../../shared/editor/together/liveDraft"
import type { Together } from "../../hooks/useTogether"
import { draftBar } from "../../styles"
import { wikiLimit } from "../../types"
import { productName } from "../../../../shared/lib/product"

function words(state: LiveState, tooLong: boolean, busy: boolean) {
    if (tooLong) return "Shorten the page to " + wikiLimit.toLocaleString() + " characters."
    if (state.status === "full") return "This draft has become too large. Publish it to go on."
    if (busy) return "Uploading a file…"
    if (state.status === "offline")
        return `No connection. ${productName} keeps trying; don’t close this page.`
    if (!state.changed) return "No changes yet"
    if (state.status === "saving") return "Saving the draft…"
    return "Draft saved"
}

export function TogetherBar({
    together,
    tooLong,
    busy,
    personal,
    close,
}: {
    together: Together
    tooLong: boolean
    busy: boolean
    personal: boolean
    close: () => void
}) {
    const { state, publish, discard, title, outside } = together
    const others = state.people
    const names = others.map((one) => one.name).join(", ")
    return (
        <div className={draftBar}>
            <small role="status" title="Everyone who can write on this page can open this draft.">
                {words(state, tooLong, busy)}
            </small>
            {others.length > 0 && (
                <span
                    className="flex items-center gap-1.5 text-xs text-ink-faint"
                    title={names + " also write here"}
                >
                    <Faces people={others} />
                    <span className="max-sm:sr-only">
                        {others.length === 1 ? names + " writes too" : names}
                    </span>
                </span>
            )}
            <Button type="button" variant="outline" size="sm" onClick={close}>
                Close
            </Button>
            {state.changed && (
                <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    disabled={discard.isPending || publish.isPending}
                    onClick={() =>
                        confirm(
                            others.length
                                ? {
                                      title: "Discard this draft for everyone?",
                                      about: names + " will lose their text too.",
                                      action: "Discard",
                                      danger: true,
                                  }
                                : {
                                      title: "Discard this draft?",
                                      about: "Everything that others wrote in it goes too.",
                                      action: "Discard",
                                      danger: true,
                                  },
                            () => discard.mutate(),
                        )
                    }
                >
                    Discard
                </Button>
            )}
            <Button
                type="submit"
                size="sm"
                disabled={
                    publish.isPending ||
                    busy ||
                    tooLong ||
                    outside ||
                    !title.trim() ||
                    !state.changed
                }
            >
                {personal ? "Save" : "Publish"}
            </Button>
        </div>
    )
}
