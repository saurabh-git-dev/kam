import type { ChatRow } from "@kam/api"
import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { useRouter } from "@tanstack/react-router"
import { Button, Input, SidePanel, sidePanelLink, sidePanelList } from "@kam/ui"
import { ChevronRight, Plus, Search, X } from "@kam/ui/icons"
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
    const [unfolded, setUnfolded] = useState<string[]>([])
    const list = useQuery({
        ...listChatsOptions(workspace, undefined, filter),
        refetchInterval: (query) => (query.state.data?.some((row) => row.working) ? 3000 : false),
    })
    const shown = words.trim().toLowerCase()
    const groups = grouped(
        list.data?.filter((row) => chatTitle(row.title).toLowerCase().includes(shown)) ?? [],
    )
    const row = (chat: ChatRow, subs: ChatRow[] = []) => (
        <AppLink
            key={chat.id}
            className={sidePanelLink + (subs.length ? " pr-8" : "")}
            href={pilotHere + "?chat=" + chat.id}
            aria-current={chat.id === id ? "page" : undefined}
            title={chatTitle(chat.title)}
            onClick={close}
        >
            <span className="grow truncate">
                {chatTitle(chat.title)}
                {(filter.sessions || chat.parentId) && (
                    <small className="block truncate text-muted">
                        {chat.parentId ? "Sub session" : chat.place}
                    </small>
                )}
            </span>
            <ChatDot chat={chat} open={chat.id === id} />
        </AppLink>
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
                {groups.map(({ chat, subs }) => {
                    if (!subs.length) return row(chat)
                    // A group stays open while one of its sub sessions is the chat shown.
                    const unfold = unfolded.includes(chat.id) || subs.some((sub) => sub.id === id)
                    return (
                        <div key={chat.id} className="relative not-last:mb-0.5">
                            {row(chat, subs)}
                            <button
                                className="absolute top-1.5 right-1 rounded-sm p-1 text-muted hover:bg-soft hover:text-foreground"
                                aria-expanded={unfold}
                                aria-label={"Sub sessions of " + chatTitle(chat.title)}
                                onClick={() =>
                                    setUnfolded(
                                        unfold
                                            ? unfolded.filter((one) => one !== chat.id)
                                            : [...unfolded, chat.id],
                                    )
                                }
                            >
                                <ChevronRight
                                    size={14}
                                    className={
                                        "transition-transform " + (unfold ? "rotate-90" : "")
                                    }
                                />
                            </button>
                            {unfold && (
                                <div className="mt-0.5 ml-3 border-l border-line pl-1">
                                    {subs.map((sub) => row(sub))}
                                </div>
                            )}
                        </div>
                    )
                })}
                {list.data && !groups.length && (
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

/** Groups each sub session under the session that opened it, when that one is listed too. */
function grouped(rows: ChatRow[]) {
    const listed = new Set(rows.map((row) => row.id))
    const top = rows.filter((row) => !row.parentId || !listed.has(row.parentId))
    return top.map((chat) => ({ chat, subs: rows.filter((sub) => sub.parentId === chat.id) }))
}

function emptyText(shown: string, filter: ChatFilter) {
    if (shown) return "No chats with that name."
    if (filter.sessions)
        return "Sessions from comments, summaries and other places are listed here."
    return filter.archived ? "No archived chats here." : "Your chats will be listed here."
}
