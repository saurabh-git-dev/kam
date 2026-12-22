import {
    Button,
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from "@kam/ui"
import {
    Archive,
    ArchiveRestore,
    MessageSquare,
    MoreHorizontal,
    Pencil,
    Trash2,
} from "@kam/ui/icons"
import { confirm } from "../../../../shared/lib/confirm"
import type { PilotChat } from "../../hooks/usePilotChat"
import { TipButton } from "../../TipButton"

export function ChatHeader({ chat, showList }: { chat: PilotChat; showList: () => void }) {
    const { id } = chat.place
    const data = chat.chat.data
    return (
        <header className="flex min-h-11 shrink-0 items-center gap-1.5 border-b border-line px-4">
            <TipButton label="Show chats" className="md:hidden" onClick={showList}>
                <MessageSquare />
            </TipButton>
            <h2 className="truncate text-sm font-semibold">
                {id ? (data?.title ?? "") : "New chat"}
            </h2>
            {id && data && (data.category || data.archived) && (
                <span className="shrink-0 text-xs text-muted">
                    {[data.category, data.archived && "Archived"].filter(Boolean).join(" · ")}
                </span>
            )}
            {id && data && (
                <DropdownMenu>
                    <DropdownMenuTrigger
                        render={<Button variant="ghost" size="icon-sm" aria-label="Chat options" />}
                    >
                        <MoreHorizontal />
                    </DropdownMenuTrigger>
                    <DropdownMenuContent className="z-50 w-40" align="end">
                        <DropdownMenuItem
                            onClick={() => {
                                const title = window.prompt("Name of this chat", data.title)?.trim()
                                if (title) chat.rename(title)
                            }}
                        >
                            <Pencil />
                            Rename
                        </DropdownMenuItem>
                        <DropdownMenuItem onClick={() => chat.archive(!data.archived)}>
                            {data.archived ? <ArchiveRestore /> : <Archive />}
                            {data.archived ? "Restore" : "Archive"}
                        </DropdownMenuItem>
                        <DropdownMenuItem
                            onClick={() =>
                                confirm(
                                    {
                                        title: "Delete this chat?",
                                        about: "This cannot be undone.",
                                        action: "Delete",
                                        danger: true,
                                    },
                                    () => chat.remove.mutate(),
                                )
                            }
                        >
                            <Trash2 />
                            Delete
                        </DropdownMenuItem>
                    </DropdownMenuContent>
                </DropdownMenu>
            )}
        </header>
    )
}
