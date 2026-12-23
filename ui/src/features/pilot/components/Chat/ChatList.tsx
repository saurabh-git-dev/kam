import type { AIChatsRow } from "@kam/api"
import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { useRouter } from "@tanstack/react-router"
import { Button, Input } from "@kam/ui"
import { Plus, Search, X } from "@kam/ui/icons"
import { listChatsOptions, type ChatFilter } from "../../../../shared/api/hooks/pilot"
import { AppLink } from "../../../../shared/components/AppLink"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingRows } from "../../../../shared/components/Loading"
import { pilotHere } from "../../hooks/usePilotChat"
import { useAnswer } from "../../pilotAnswer"
import { AnswerDot } from "../../PilotDot"
import { TipButton } from "../../TipButton"
import { ChatFilterMenu, filterName } from "./ChatFilter"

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
    const chats = list.data?.filter((row) => row.title.toLowerCase().includes(shown)) ?? []
    return (
        <aside
            aria-label="Your chats"
            data-open={open || undefined}
            className="flex w-65 shrink-0 flex-col gap-2.5 border-r border-line bg-sidebar p-3 max-md:invisible max-md:absolute max-md:inset-y-0 max-md:left-0 max-md:z-20 max-md:w-[min(300px,86vw)] max-md:-translate-x-full max-md:transition-[translate,visibility] max-md:duration-150 max-md:data-open:visible max-md:data-open:translate-x-0"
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
            {filter.archived && (
                <p className="px-2 text-xs font-medium text-muted">{filterName(filter)}</p>
            )}
            <nav aria-label="Chats" className="min-h-0 grow overflow-y-auto">
                {list.isPending && <LoadingRows label="Loading chats" className="px-2" />}
                <ErrorText error={list.error} />
                {chats.map((row) => (
                    <AppLink
                        key={row.id}
                        className="flex w-full items-center gap-2 rounded-md p-2 text-[13px] font-medium transition-colors hover:bg-muted aria-[current=page]:bg-primary/12 aria-[current=page]:text-(--link)"
                        href={pilotHere + "?chat=" + row.id}
                        aria-current={row.id === id ? "page" : undefined}
                        title={row.title}
                        onClick={close}
                    >
                        <span className="grow truncate">{row.title}</span>
                        <ChatDot chat={row} open={row.id === id} />
                    </AppLink>
                ))}
                {list.data && !chats.length && (
                    <p className="px-2 py-3 text-xs text-muted">{emptyText(shown, filter)}</p>
                )}
            </nav>
            <p className="px-2 text-xs text-muted">
                Only you can see your chats. They are deleted after 90 days without use. Summaries
                and answers from elsewhere start archived.
            </p>
        </aside>
    )
}

function ChatDot({ chat, open }: { chat: AIChatsRow; open: boolean }) {
    const working = !!useAnswer(chat.id) || chat.working
    // An open chat shows its answer itself.
    if (!working && (!chat.unread || open)) return null
    return <AnswerDot working={working} />
}

function emptyText(shown: string, filter: ChatFilter) {
    if (shown) return "No chats with that name."
    return filter.archived ? "No archived chats here." : "Your chats will be listed here."
}
