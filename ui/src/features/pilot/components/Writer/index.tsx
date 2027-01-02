import { Button, DialogBody, DialogDescription, DialogHeader, DialogTitle } from "@kam/ui"
import type { Editor } from "@tiptap/core"
import { confirm } from "../../../../shared/lib/confirm"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Popup } from "../../../settings/SettingsParts"
import { usePilotWriterChat } from "../../hooks/usePilotWriterChat"
import { Steps } from "../../PilotSteps"
import { Earlier } from "./Earlier"
import { forPage, forSelection, longest } from "./pageText"
import { WriterForm } from "./WriterForm"
import { WriterText } from "./WriterText"

export function Writer({
    editor,
    title,
    page,
    close,
}: {
    editor: Editor
    title: string
    page?: string
    close: () => void
}) {
    const w = usePilotWriterChat(editor, title, page)
    const { place, busy, chat, text, edit, pointing } = w
    const tooLong = place.selected.length > longest
    const locked = !!w.saved.data?.locked
    return (
        <Popup
            value={editor}
            wide
            onClose={() => {
                if (pointing.close) return pointing.close()
                // What Pilot wrote is kept in the chat. Only own changes would be lost.
                if (!edit || edit.text === edit.from) return close()
                confirm(
                    { title: "Close without using your changes?", action: "Close", danger: true },
                    close,
                )
            }}
        >
            {() => (
                <>
                    <DialogHeader>
                        <DialogTitle>Pilot</DialogTitle>
                        <DialogDescription>
                            {place.selected
                                ? "Pilot rewrites the text you selected. Nothing changes until you use it."
                                : "Say what this page needs. Pilot uses the work items and wiki pages that you can open."}
                        </DialogDescription>
                    </DialogHeader>
                    {/* The wish and its buttons stay below the part that scrolls. */}
                    <DialogBody className="gap-3">
                        {place.selected && !busy && !text && (
                            <blockquote className="line-clamp-3 border-l-2 pl-3 text-sm text-ink-faint">
                                {place.selected}
                            </blockquote>
                        )}
                        {tooLong && (
                            <p role="alert" className="text-sm">
                                This is too much text to change at once. Select a smaller part.
                            </p>
                        )}
                        {!busy && !chat && !tooLong && (place.selected || place.before) && (
                            <div
                                className="flex flex-wrap gap-2"
                                role="group"
                                aria-label="Ready-made wishes"
                            >
                                {(place.selected ? forSelection : forPage).map(([name, wish]) => (
                                    <Button
                                        key={name}
                                        type="button"
                                        size="sm"
                                        variant="outline"
                                        onClick={() => w.start.mutate({ text: wish, look: false })}
                                    >
                                        {name}
                                    </Button>
                                ))}
                            </div>
                        )}
                        {!chat && !busy && page && <Earlier page={page} open={w.open} />}
                        {locked && (
                            <p role="status">
                                This chat is locked, because you no longer have access to a project
                                it has read.
                            </p>
                        )}
                        {w.steps.length > 0 && <Steps steps={w.steps} />}
                        <WriterText writer={w} />
                        <ErrorText error={w.problem} />
                    </DialogBody>
                    {!tooLong && !locked && <WriterForm writer={w} close={close} />}
                </>
            )}
        </Popup>
    )
}
