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

// The value of a choice: "" for the chats in use, "archived" for every archived one, or "archived:" and a category.
function valueOf(filter: ChatFilter) {
    if (!filter.archived) return ""
    return filter.category == null ? "archived" : "archived:" + filter.category
}

function filterOf(value: string): ChatFilter {
    if (value === "") return {}
    if (value === "archived") return { archived: true }
    return { archived: true, category: value.slice("archived:".length) }
}

export function filterName(filter: ChatFilter) {
    if (!filter.archived) return ""
    return filter.category == null ? "Archived" : "Archived · " + filter.category
}

/** Narrows the chat list to archived chats, or to those of one category the person's chats have. Hidden until there are any. */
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
    const categories = filters.data?.categories ?? []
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
                    value={valueOf(filter)}
                    onValueChange={(value) => setFilter(filterOf(value as string))}
                >
                    <DropdownMenuRadioItem value="">
                        <MessageSquare size={15} />
                        Chats
                    </DropdownMenuRadioItem>
                    <DropdownMenuRadioItem value="archived">
                        <Archive size={15} />
                        Archived
                    </DropdownMenuRadioItem>
                    {categories.map((category) => (
                        <DropdownMenuRadioItem key={category} value={"archived:" + category} inset>
                            {category}
                        </DropdownMenuRadioItem>
                    ))}
                </DropdownMenuRadioGroup>
            </DropdownMenuContent>
        </DropdownMenu>
    )
}
