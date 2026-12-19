import type { MouseEvent, ReactNode } from "react"
import { MoreHorizontal } from "@kam/ui/icons"
import {
    Button,
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from "@kam/ui"
import type { Spot } from "./EditorTools"
import { Markdown } from "./Markdown"
import { copy } from "../lib/copy"

/** Text that starts being edited where it is clicked. Links, files and buttons in it keep working. */
export function EditableText({ text, edit }: { text: string; edit?: (at: Spot) => void }) {
    function click(event: MouseEvent<HTMLDivElement>) {
        const target = event.target as Element
        // A selection is for copying. The preview of a file is drawn elsewhere but reports its clicks here.
        if (!edit || !getSelection()?.isCollapsed || !event.currentTarget.contains(target)) return
        if (target.closest("a, button, video, audio, summary")) return
        const blocks = [...(event.currentTarget.firstElementChild?.children ?? [])]
        const block = blocks.findIndex((one) => event.clientY <= one.getBoundingClientRect().bottom)
        const top = blocks[block]?.getBoundingClientRect().top ?? 0
        edit({ block, left: event.clientX, down: Math.max(2, event.clientY - top) })
    }
    return (
        // oxlint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-static-element-interactions -- a click starts editing where it lands; the keyboard edits from the options menu
        <div className={edit ? "cursor-text" : undefined} onClick={click}>
            <Markdown text={text} />
        </div>
    )
}

export function TextMenu({
    label,
    text,
    edit,
    editMarkdown,
    children,
}: {
    label: string
    text: string
    edit?: () => void
    editMarkdown?: () => void
    children?: ReactNode
}) {
    return (
        <DropdownMenu>
            <DropdownMenuTrigger
                render={<Button variant="ghost" size="icon-sm" />}
                aria-label={label + " options"}
                title={label + " options"}
            >
                <MoreHorizontal size={15} />
            </DropdownMenuTrigger>
            <DropdownMenuContent className="z-70 w-44">
                {edit && <DropdownMenuItem onClick={edit}>Edit</DropdownMenuItem>}
                {editMarkdown && (
                    <DropdownMenuItem onClick={editMarkdown}>Edit as Markdown</DropdownMenuItem>
                )}
                <DropdownMenuItem onClick={() => void copy(text).catch(() => {})}>
                    Copy Markdown
                </DropdownMenuItem>
                {children}
            </DropdownMenuContent>
        </DropdownMenu>
    )
}
