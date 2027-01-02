import {
    Badge,
    Button,
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from "@kam/ui"
import {
    Archive,
    ArchiveRestore,
    ChevronLeft,
    MessageSquare,
    MoreHorizontal,
    Pencil,
    Trash2,
} from "@kam/ui/icons"
import { AppLink } from "../../../../shared/components/AppLink"
import { confirm } from "../../../../shared/lib/confirm"
import type { PilotChat } from "../../hooks/usePilotChat"
import { TipButton } from "../../TipButton"
import { chatTitle } from "../../chatTitle"
import { chatAddress } from "../../../../shared/lib/chatAddress"

export function ChatHeader({ chat, showList }: { chat: PilotChat; showList: () => void }) {
    const { id } = chat.place
    const data = chat.chat.data
    return (
        <header className="flex min-h-11 shrink-0 items-center gap-1.5 border-b border-line px-4">
            <TipButton label="Show chats" className="md:hidden" onClick={showList}>
                <MessageSquare />
            </TipButton>
            {id && data?.parent && (
                <AppLink
                    href={chatAddress(data.parent.id)}
                    className="flex max-w-[40%] shrink-0 items-center gap-0.5 text-sm text-ink-faint hover:text-ink"
                    aria-label={"Back to " + chatTitle(data.parent.title)}
                >
                    <ChevronLeft size={15} aria-hidden />
                    <span className="truncate">{chatTitle(data.parent.title)}</span>
                </AppLink>
            )}
            <h2 className="truncate text-sm font-semibold">
                {id ? (data ? chatTitle(data.title) : "") : "New chat"}
            </h2>
            {id && data?.archived && (
                <Badge variant="outline" className="shrink-0">
                    Archived
                </Badge>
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
