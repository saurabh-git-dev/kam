import { useQuery } from "@tanstack/react-query"
import {
    Button,
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuRadioGroup,
    DropdownMenuRadioItem,
    DropdownMenuTrigger,
} from "@kam/ui"
import { Archive, Filter, Layers, MessageSquare } from "@kam/ui/icons"
import { chatFiltersOptions, type ChatFilter } from "../../../../shared/api/hooks/pilot"

export function filterName(filter: ChatFilter) {
    if (filter.sessions) return "Pilot Sessions: every other place"
    return filter.archived ? "Archived" : ""
}

const value = (filter: ChatFilter) =>
    filter.sessions ? "sessions" : filter.archived ? "archived" : ""

/** Switches the chat list between the chats in use, the archived ones and the sessions of other places. Hidden until
 * there is more than the chats in use. */
export function ChatFilterMenu({
    workspace,
    filter,
    setFilter,
}: {
    workspace: string
    filter: ChatFilter
    setFilter: (filter: ChatFilter) => void
}) {
    const filters = useQuery(chatFiltersOptions(workspace))
    if (!filters.data?.archived && !filters.data?.sessions && !value(filter)) return null
    return (
        <DropdownMenu>
            <DropdownMenuTrigger
                render={
                    <Button
                        size="icon-sm"
                        variant={value(filter) ? "secondary" : "outline"}
                        title="Show chats"
                        aria-label="Show chats"
                    />
                }
            >
                <Filter />
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="w-auto min-w-44">
                <DropdownMenuRadioGroup
                    value={value(filter)}
                    onValueChange={(next) =>
                        setFilter(
                            next === "archived"
                                ? { archived: true }
                                : next === "sessions"
                                  ? { sessions: true }
                                  : {},
                        )
                    }
                >
                    <DropdownMenuRadioItem value="">
                        <MessageSquare size={15} />
                        Chats
                    </DropdownMenuRadioItem>
                    <DropdownMenuRadioItem value="archived">
                        <Archive size={15} />
                        Archived
                    </DropdownMenuRadioItem>
                    <DropdownMenuRadioItem value="sessions">
                        <Layers size={15} />
                        Pilot Sessions
                    </DropdownMenuRadioItem>
                </DropdownMenuRadioGroup>
            </DropdownMenuContent>
        </DropdownMenu>
    )
}
