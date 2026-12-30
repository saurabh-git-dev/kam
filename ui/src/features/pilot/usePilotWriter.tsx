import { createPortal } from "react-dom"
import type { Editor } from "@tiptap/core"
import { currentWorkspace } from "../../shared/lib/batch"
import { Writer } from "./components/Writer"
import { usePilotStatus } from "./usePilotStatus"

export function usePilotWriter(title: string, page?: string) {
    const ai = usePilotStatus(currentWorkspace())
    if (!ai.data?.enabled) return undefined
    // Outside the form of the page: browsers don't report that a form inside another one is sent, and load the page
    // again instead. React still passes events on to that form, which publishes, so they stop here.
    return (editor: Editor, close: () => void) =>
        createPortal(
            <div
                role="presentation"
                className="contents"
                onSubmit={(event) => event.stopPropagation()}
                onKeyDown={(event) => event.stopPropagation()}
                onBlur={(event) => event.stopPropagation()}
            >
                <Writer editor={editor} title={title} page={page} close={close} />
            </div>,
            document.body,
        )
}
