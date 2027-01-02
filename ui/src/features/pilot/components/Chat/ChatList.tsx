import type { SessionRow as Row } from "@kam/api"
import { useDeferredValue, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { useRouter } from "@tanstack/react-router"
import { Button, ResizeEdge, SearchInput, SidePanel, sidePanelList } from "@kam/ui"
import { ChevronRight, Plus, X } from "@kam/ui/icons"
import {
    sessionListLimit,
    listSessionsOptions,
    type SessionFilter,
} from "../../../../shared/api/hooks/pilot"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingChats } from "../../../../shared/components/LoadingPages"
import { TipButton } from "../../TipButton"
import { needsAttention } from "../Subs/states"
import { ChatChips, ChatFilterMenu, filterName } from "./ChatFilter"
import { ChatRow } from "./ChatRow"
import { chatTitle } from "../../chatTitle"
import { pilotHere } from "../../../../shared/lib/chatAddress"
import { chatListWidths, useChatListWidth } from "../../hooks/useChatListWidth"

const refetchInterval = (query: { state: { data?: Row[] } }) =>
    query.state.data?.some((row) => row.working || row.state === "working") ? 3000 : false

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
    const { width, setWidth } = useChatListWidth()
    const [words, setWords] = useState("")
    const [filter, setFilter] = useState<SessionFilter>({})
    // A group a person opened or closed stays so; any other follows its sub sessions.
    const [chosen, setChosen] = useState<Record<string, boolean>>({})
    const all = useQuery({ ...listSessionsOptions(workspace, undefined, filter), refetchInterval })
    const shown = words.trim().toLowerCase()
    // A full list may have more than was read, so its search asks kam; a shorter one is searched here.
    const asked = useDeferredValue(all.data?.length === sessionListLimit ? shown : "")
    const list = useQuery({
        ...listSessionsOptions(workspace, undefined, filter, asked),
        refetchInterval,
    })
    const groups = grouped(
        list.data?.filter((row) => chatTitle(row.title).toLowerCase().includes(shown)) ?? [],
    )
    const row = (chat: Row, subs: Row[] = []) => (
        <ChatRow
            key={chat.id}
            chat={chat}
            subs={subs}
            open={chat.id === id}
            places={!!filter.sessions}
            close={close}
        />
    )
    return (
        <SidePanel
            label="Your chats"
            open={open}
            close={close}
            closeLabel="Close chats"
            width={width}
            edge={
                <ResizeEdge
                    label="Width of the chats"
                    width={width}
                    min={chatListWidths.min}
                    max={chatListWidths.max}
                    onWidthChange={setWidth}
                />
            }
        >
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
                <div className="grow">
                    <SearchInput
                        aria-label="Search your chats"
                        placeholder="Search chats"
                        value={words}
                        onChange={(event) => setWords(event.target.value)}
                    />
                </div>
                <ChatFilterMenu workspace={workspace} filter={filter} setFilter={setFilter} />
            </div>
            <ChatChips
                workspace={workspace}
                filter={filter}
                setFilter={setFilter}
                attention={!!all.data?.some((one) => needsAttention(one.state))}
            />
            {(filter.archived || filter.sessions) && (
                <p className="px-2 text-xs font-medium text-ink-faint">{filterName(filter)}</p>
            )}
            <nav aria-label="Chats" className={sidePanelList}>
                {list.isPending && <LoadingChats />}
                <ErrorText error={list.error} />
                {groups.map(({ chat, subs }) => {
                    if (!subs.length) return row(chat)
                    const unfold =
                        chosen[chat.id] ??
                        subs.some(
                            (sub) =>
                                sub.id === id ||
                                sub.state === "working" ||
                                needsAttention(sub.state),
                        )
                    return (
                        <div key={chat.id} className="relative not-last:mb-0.5">
                            {row(chat, subs)}
                            <button
                                className="absolute top-1.5 right-1 rounded-sm p-1 text-ink-faint hover:bg-hover hover:text-ink"
                                aria-expanded={unfold}
                                aria-label={"Sub sessions of " + chatTitle(chat.title)}
                                onClick={() => setChosen({ ...chosen, [chat.id]: !unfold })}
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
                    <p className="px-2 py-3 text-xs text-ink-faint">{emptyText(shown, filter)}</p>
                )}
            </nav>
        </SidePanel>
    )
}

/** Groups each sub session under the session that opened it, when that one is listed too. */
function grouped(rows: Row[]) {
    const listed = new Set(rows.map((row) => row.id))
    const top = rows.filter((row) => !row.parentId || !listed.has(row.parentId))
    return top.map((chat) => ({ chat, subs: rows.filter((sub) => sub.parentId === chat.id) }))
}

function emptyText(shown: string, filter: SessionFilter) {
    if (shown) return "No chats with that name."
    if (filter.attention) return "Nothing here needs attention."
    if (filter.sessions)
        return "Sessions from comments, summaries and other places are listed here."
    return filter.archived ? "No archived chats here." : "Your chats will be listed here."
}
