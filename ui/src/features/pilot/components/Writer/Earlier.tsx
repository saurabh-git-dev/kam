import { useQuery } from "@tanstack/react-query"
import { History } from "@kam/ui/icons"
import { listSessionsOptions } from "../../../../shared/api/hooks/pilot"
import { currentWorkspace } from "../../../../shared/lib/batch"
import { dateText } from "../../../../shared/lib/dates"
import { chatTitle } from "../../chatTitle"

export function Earlier({ page, open }: { page: string; open: (chat: string) => void }) {
    const list = useQuery(listSessionsOptions(currentWorkspace(), page))
    if (!list.data?.length) return null
    return (
        <section aria-label="Earlier texts for this page" className="grid gap-1">
            <h3 className="text-xs font-medium text-ink-faint">Earlier texts for this page</h3>
            <ul className="grid">
                {list.data.slice(0, 5).map((chat) => (
                    <li key={chat.id}>
                        <button
                            type="button"
                            className="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm hover:bg-hover"
                            onClick={() => open(chat.id)}
                        >
                            <History size={14} className="shrink-0 text-ink-faint" />
                            <span className="truncate">{chatTitle(chat.title)}</span>
                            <span className="ml-auto shrink-0 text-xs text-ink-faint">
                                {dateText(chat.usedAt)}
                            </span>
                        </button>
                    </li>
                ))}
            </ul>
        </section>
    )
}
