import type { ChatRow } from "@kam/api"
import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { useRouter } from "@tanstack/react-router"
import { Button, Input, SidePanel, sidePanelLink, sidePanelList } from "@kam/ui"
import { Plus, Search, X } from "@kam/ui/icons"
import { listChatsOptions, type ChatFilter } from "../../../../shared/api/hooks/pilot"
import { AppLink } from "../../../../shared/components/AppLink"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingChats } from "../../../../shared/components/LoadingPages"
import { pilotHere } from "../../hooks/usePilotChat"
import { useAnswer } from "../../pilotAnswer"
import { AnswerDot } from "../../PilotDot"
import { TipButton } from "../../TipButton"
import { ChatFilterMenu, filterName } from "./ChatFilter"
import { chatTitle } from "../../chatTitle"

export function ChatList({
    workspace,
    id,
    open,
    close,
}: {
    workspace: string
    id?: string
    open: boolean
    close: () => void
}) {
    const router = useRouter()
    const [words, setWords] = useState("")
    const [filter, setFilter] = useState<ChatFilter>({})
    const list = useQuery({
        ...listChatsOptions(workspace, undefined, filter),
        refetchInterval: (query) => (query.state.data?.some((row) => row.working) ? 3000 : false),
    })
    const shown = words.trim().toLowerCase()
    const chats = nested(
        list.data?.filter((row) => chatTitle(row.title).toLowerCase().includes(shown)) ?? [],
    )
    return (
        <SidePanel label="Your chats" open={open} close={close} closeLabel="Close chats">
            <div className="flex gap-2">
                <Button
                    size="sm"
                    variant="outline"
                    className="grow"
                    onClick={() => {
                        close()
                        router.history.push(pilotHere)
                    }}
                >
                    <Plus />
                    New chat
                </Button>
                <TipButton label="Close chats" className="md:hidden" onClick={close}>
                    <X />
                </TipButton>
            </div>
            <div className="flex items-center gap-2">
                <div className="relative grow">
                    <Search
                        size={14}
                        aria-hidden
                        className="pointer-events-none absolute top-2.5 left-2.5 text-muted"
                    />
                    <Input
                        type="search"
                        aria-label="Search your chats"
                        placeholder="Search chats"
                        className="mt-0 pl-8"
                        value={words}
                        onChange={(event) => setWords(event.target.value)}
                    />
                </div>
                <ChatFilterMenu workspace={workspace} filter={filter} setFilter={setFilter} />
            </div>
            {(filter.archived || filter.sessions) && (
                <p className="px-2 text-xs font-medium text-muted">{filterName(filter)}</p>
            )}
            <nav aria-label="Chats" className={sidePanelList}>
                {list.isPending && <LoadingChats />}
                <ErrorText error={list.error} />
                {chats.map((row) => (
                    <AppLink
                        key={row.id}
                        className={sidePanelLink}
                        href={pilotHere + "?chat=" + row.id}
                        aria-current={row.id === id ? "page" : undefined}
                        title={chatTitle(row.title)}
                        onClick={close}
                    >
                        <span className={"grow truncate" + (row.parentId ? " pl-4" : "")}>
                            {chatTitle(row.title)}
                            {filter.sessions && (
                                <small className="block truncate text-muted">{row.place}</small>
                            )}
                        </span>
                        <ChatDot chat={row} open={row.id === id} />
                    </AppLink>
                ))}
                {list.data && !chats.length && (
                    <p className="px-2 py-3 text-xs text-muted">{emptyText(shown, filter)}</p>
                )}
            </nav>
        </SidePanel>
    )
}

function ChatDot({ chat, open }: { chat: ChatRow; open: boolean }) {
    const working = !!useAnswer(chat.id) || chat.working
    // An open chat shows its answer itself.
    if (!working && (!chat.unread || open)) return null
    return <AnswerDot working={working} />
}

/** Puts each sub session right under its parent, when the parent is listed too. */
function nested(rows: ChatRow[]) {
    const listed = new Set(rows.map((row) => row.id))
    const top = rows.filter((row) => !row.parentId || !listed.has(row.parentId))
    return top.flatMap((row) => [row, ...rows.filter((sub) => sub.parentId === row.id)])
}

function emptyText(shown: string, filter: ChatFilter) {
    if (shown) return "No chats with that name."
    if (filter.sessions)
        return "Sessions from comments, summaries and other places are listed here."
    return filter.archived ? "No archived chats here." : "Your chats will be listed here."
}
