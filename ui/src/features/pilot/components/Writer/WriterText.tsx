import { Button } from "@kam/ui"
import { ChevronLeft, ChevronRight, Pencil, RefreshCw } from "@kam/ui/icons"
import { Markdown } from "../../../../shared/editor/Markdown"
import { TextEditor } from "../../../../shared/editor/TextEditor"
import { LivelyMark } from "../../../../shared/lively/LivelyMark"
import type { WriterChat } from "../../hooks/usePilotWriterChat"
import { endings } from "../../PilotSteps"
import { TipButton } from "../../TipButton"

function TextChoice({ writer: w }: { writer: WriterChat }) {
    const { texts, at, edit } = w
    return (
        <div
            className="flex flex-wrap items-center gap-1"
            role="group"
            aria-label="Text from Pilot"
        >
            {texts.length > 1 && (
                <>
                    <TipButton
                        label="Earlier text"
                        disabled={at === 0 || !!edit}
                        onClick={() => w.choose(at - 1)}
                    >
                        <ChevronLeft />
                    </TipButton>
                    <span className="text-xs text-ink-faint" aria-live="polite">
                        Text {at + 1} of {texts.length}
                    </span>
                    <TipButton
                        label="Later text"
                        disabled={at === texts.length - 1 || !!edit}
                        onClick={() => w.choose(at + 1)}
                    >
                        <ChevronRight />
                    </TipButton>
                </>
            )}
            <span className="ml-auto flex gap-1">
                {!edit && w.shown && (
                    <Button
                        type="button"
                        size="sm"
                        variant="ghost"
                        onClick={() => w.startEdit.mutate()}
                    >
                        <Pencil /> Edit
                    </Button>
                )}
                <Button
                    type="button"
                    size="sm"
                    variant="ghost"
                    aria-pressed={w.over}
                    onClick={() => {
                        w.setOver(!w.over)
                        if (!w.over && !w.wish.trim()) w.setWish(w.firstQuestion)
                        w.pointing.box.current?.focus()
                    }}
                >
                    <RefreshCw /> Write again
                </Button>
            </span>
        </div>
    )
}

export function WriterText({ writer: w }: { writer: WriterChat }) {
    const { busy, text, edit, current } = w
    const ending = !busy && current?.ending
    return (
        <>
            {busy && !text && (
                <p role="status" className="flex items-center gap-2 text-sm text-ink-faint">
                    <LivelyMark
                        size={22}
                        loop="think"
                        off={
                            <RefreshCw
                                size={14}
                                className="animate-spin motion-reduce:animate-none"
                            />
                        }
                    />{" "}
                    Pilot is writing…
                </p>
            )}
            {!busy && w.texts.length > 0 && <TextChoice writer={w} />}
            {edit && (
                <TextEditor
                    label="Text from Pilot"
                    name="pilot-text"
                    defaultValue={edit.from}
                    rows={8}
                    autoFocus
                    onChange={(next) => w.setEdit({ from: edit.from, text: next })}
                />
            )}
            {!edit && text && (
                // Focusable, so that a long text scrolls from the keyboard too.
                <div
                    className="max-h-[50dvh] overflow-y-auto rounded-lg border p-4 text-[15px]"
                    tabIndex={0}
                    role="region"
                    aria-label="Text from Pilot"
                    aria-busy={busy}
                >
                    <Markdown text={text} pilot />
                </div>
            )}
            {ending && <p role="status">{endings[ending]}</p>}
            {!busy && current && !text && !ending && (
                <p role="status">Pilot had no text for this.</p>
            )}
            {!busy && text && w.steps.some((step) => !step.failed) && (
                <p className="text-xs text-ink-faint">
                    Pilot read what you can open. Check that everyone who can read this page may see
                    it too.
                </p>
            )}
        </>
    )
}
