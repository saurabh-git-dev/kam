import type { JSONContent } from "@tiptap/core"
import { Button } from "@kam/ui"
import { useState, type ReactNode } from "react"
import { CopyText } from "../../components/linked"
import { Diagram } from "./Diagram"

/** The code block at the end of a text whose closing fence is missing, as while Pilot is still writing it. */
export function unfinishedCode(doc: JSONContent, text: string) {
    let last: JSONContent | undefined = doc
    // A fold is only read as one once it is closed, and so is all code in it.
    while (last && last.type !== "codeBlock" && last.type !== "fold") last = last.content?.at(-1)
    if (last?.type !== "codeBlock") return
    // The fence can be in a quote or a note, where every line starts with ">".
    const line = text.split("\n").findLast((one) => /[^\s>]/.test(one)) ?? ""
    return /^[\s>]*(`{3,}|~{3,})\s*$/.test(line) ? undefined : last
}

/** A diagram that Pilot wrote: the picture, where it is from, and its source. */
export function PilotDiagram({ source, children }: { source: string; children: ReactNode }) {
    const [open, setOpen] = useState(false)
    return (
        <Diagram
            source={source}
            below={
                <>
                    <div className="sticky left-0 mt-1 flex flex-wrap items-center gap-1 text-xs text-muted">
                        <span className="mr-auto">Drawn from Pilot's answer</span>
                        <Button
                            type="button"
                            variant="ghost"
                            size="xs"
                            aria-expanded={open}
                            onClick={() => setOpen(!open)}
                        >
                            {open ? "Hide source" : "Show source"}
                        </Button>
                        {/* The open source has a copy button of its own. */}
                        {!open && <CopyText label="Copy source" text={() => source} />}
                    </div>
                    {open && children}
                </>
            }
        >
            {children}
        </Diagram>
    )
}
