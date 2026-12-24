import { useQuery } from "@tanstack/react-query"
import {
    Button,
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuRadioGroup,
    DropdownMenuRadioItem,
    DropdownMenuTrigger,
} from "@kam/ui"
import { Archive, Filter, MessageSquare } from "@kam/ui/icons"
import { chatFiltersOptions, type ChatFilter } from "../../../../shared/api/hooks/pilot"

export function filterName(filter: ChatFilter) {
    return filter.archived ? "Archived" : ""
}

/** Switches the chat list between the chats in use and the archived ones. Hidden until there are archived chats. */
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
    if (!filters.data?.archived && !filter.archived) return null
    return (
        <DropdownMenu>
            <DropdownMenuTrigger
                render={
                    <Button
                        size="icon-sm"
                        variant={filter.archived ? "secondary" : "outline"}
                        title="Show chats"
                        aria-label="Show chats"
                    />
                }
            >
                <Filter />
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="w-auto min-w-44">
                <DropdownMenuRadioGroup
                    value={filter.archived ? "archived" : ""}
                    onValueChange={(value) =>
                        setFilter(value === "archived" ? { archived: true } : {})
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
                </DropdownMenuRadioGroup>
            </DropdownMenuContent>
        </DropdownMenu>
    )
}
