import { Button } from "@kam/ui"
import { Copy, History, MoreHorizontal, Pencil, SquareCode } from "@kam/ui/icons"
import { useState } from "react"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Copied, useCopied } from "../../../../shared/components/Loading"
import { copy } from "../../../../shared/lib/copy"
import { ActionMenu, type MenuEntry } from "../../../board/components/ProjectBoard/ActionMenu"

/** The description's menu, as a comment's: edit, edit as Markdown, its versions when it has more than one, and copy. */
export function DescriptionMenu({
    text,
    edit,
    editMarkdown,
    versions,
}: {
    text: string
    edit?: () => void
    editMarkdown?: () => void
    versions?: () => void
}) {
    const [copied, setCopied] = useCopied()
    const [failed, setFailed] = useState<Error | null>(null)
    const entries: MenuEntry[] = [
        ...(edit ? [{ label: "Edit", icon: Pencil, run: edit }] : []),
        ...(editMarkdown
            ? [{ label: "Edit as Markdown", icon: SquareCode, run: editMarkdown }]
            : []),
        ...(versions ? [{ label: "Versions", icon: History, run: versions }] : []),
        {
            label: "Copy Markdown",
            icon: Copy,
            run: () => void copy(text).then(setCopied, (error: Error) => setFailed(error)),
        },
    ]
    return (
        <>
            <ActionMenu
                title="Description"
                entries={entries}
                narrow
                trigger={
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        className="relative"
                        title="Description options"
                        aria-label="Description options"
                    >
                        <MoreHorizontal size={15} />
                        <Copied show={copied} />
                    </Button>
                }
            />
            <ErrorText error={failed} />
        </>
    )
}
