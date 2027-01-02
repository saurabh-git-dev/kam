import {
    Button,
    Dialog,
    DialogBody,
    DialogContent,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    Textarea,
} from "@kam/ui"
import { useState } from "react"
import { ErrorText } from "../../../../shared/components/ErrorText"
import type { Memories } from "./useMemories"

const limit = 500

/** Adds a memory or changes one, in up to 500 characters. */
export function MemoryDialog({ page }: { page: Memories }) {
    const start = page.dialog
    const [text, setText] = useState(start?.text ?? "")
    if (!start) return null
    const tidy = text.trim()
    return (
        <Dialog open onOpenChange={(open) => !open && page.close()}>
            <DialogContent size="md">
                <DialogHeader>
                    <DialogTitle>{start.editing ? "Edit memory" : "Add memory"}</DialogTitle>
                </DialogHeader>
                <form
                    className="contents"
                    onSubmit={(event) => {
                        event.preventDefault()
                        page.save(tidy)
                    }}
                >
                    <DialogBody className="gap-3">
                        <Textarea
                            aria-label="What Pilot remembers"
                            autoFocus
                            value={text}
                            maxLength={limit}
                            placeholder="For example: release notes are written in British English."
                            onChange={(event) => setText(event.target.value)}
                        />
                        <span className="text-xs text-ink-faint">
                            {text.length} of {limit} characters
                        </span>
                        <ErrorText error={page.saveError} />
                    </DialogBody>
                    <DialogFooter>
                        <Button type="button" variant="secondary" onClick={page.close}>
                            Cancel
                        </Button>
                        <Button type="submit" disabled={!tidy || page.saving}>
                            Save
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    )
}
