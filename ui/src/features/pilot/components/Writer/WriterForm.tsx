import { useEffect } from "react"
import { Button, Textarea } from "@kam/ui"
import { ArrowUp, Square } from "@kam/ui/icons"
import type { WriterChat } from "../../hooks/usePilotWriterChat"
import { PointButtons } from "../../usePointing"

function placeholder({ changing, place }: WriterChat) {
    if (changing) return "What should be different?"
    if (place.selected) return "Or say what to change…"
    return "For example: the findings of #… Type # for a work item or page, @ for a person"
}

/** What Pilot should write or change, and the buttons that send it or put the text in the page. */
export function WriterForm({ writer: w, close }: { writer: WriterChat; close: () => void }) {
    const { busy, text, place, pointing, insert } = w
    // The window gives the focus to its first button when it opens. Typing comes first here.
    useEffect(() => {
        const node = pointing.box.current
        if (node) setTimeout(() => node.focus())
    }, [pointing.box])
    return (
        <form
            className="grid gap-3"
            onSubmit={(event) => {
                event.preventDefault()
                w.send()
            }}
        >
            <Textarea
                ref={pointing.box}
                className="min-h-0"
                rows={2}
                maxLength={2000}
                aria-label={w.changing ? "What should be different" : "What should Pilot write"}
                placeholder={placeholder(w)}
                value={w.wish}
                {...pointing.aria}
                onChange={(event) => {
                    w.setWish(event.target.value)
                    pointing.look(event.target)
                }}
                onClick={(event) => pointing.look(event.currentTarget)}
                onKeyDown={(event) => {
                    if (pointing.key(event)) return
                    if (event.key !== "Enter" || event.shiftKey || event.nativeEvent.isComposing)
                        return
                    event.preventDefault()
                    w.send()
                }}
            />
            {pointing.list}
            <footer className="flex flex-wrap justify-end gap-2">
                <span className="mr-auto flex gap-1">
                    <PointButtons start={pointing.start} disabled={busy} />
                </span>
                {busy ? (
                    <Button
                        type="button"
                        variant="outline"
                        disabled={!w.answer}
                        onClick={() => w.answer?.stop()}
                    >
                        <Square size={14} /> Stop
                    </Button>
                ) : (
                    <Button
                        type="submit"
                        variant={text ? "outline" : "default"}
                        disabled={!w.wish.trim()}
                    >
                        <ArrowUp size={14} /> {w.changing ? "Change it" : "Write"}
                    </Button>
                )}
                {!busy && text && place.selected && (
                    <Button
                        type="button"
                        variant="outline"
                        disabled={insert.isPending}
                        onClick={() => insert.mutate({ below: true, close })}
                    >
                        Insert below
                    </Button>
                )}
                {!busy && text && (
                    <Button
                        type="button"
                        disabled={insert.isPending}
                        onClick={() => insert.mutate({ below: false, close })}
                    >
                        {place.selected ? "Replace" : "Insert"}
                    </Button>
                )}
            </footer>
        </form>
    )
}
