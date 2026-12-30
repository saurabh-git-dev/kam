import { useQuery } from "@tanstack/react-query"
import {
    Button,
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuRadioGroup,
    DropdownMenuRadioItem,
    DropdownMenuTrigger,
} from "@kam/ui"
import { Archive, ChevronDown, Filter, Layers, MessageSquare } from "@kam/ui/icons"
import { sessionFiltersOptions, type SessionFilter } from "../../../../shared/api/hooks/pilot"

export function filterName(filter: SessionFilter) {
    if (filter.sessions) return "Other sessions"
    return filter.archived ? "Archived Chats" : ""
}

const value = (filter: SessionFilter) =>
    filter.sessions ? "sessions" : filter.archived ? "archived" : ""

/** Switches the chat list between the chats in use, the archived ones and the sessions of other places. Hidden until
 * there is more than the chats in use. */
export function ChatFilterMenu({
    workspace,
    filter,
    setFilter,
}: {
    workspace: string
    filter: SessionFilter
    setFilter: (filter: SessionFilter) => void
}) {
    const filters = useQuery(sessionFiltersOptions(workspace))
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
                    {(filters.data?.archived || filter.archived) && (
                        <DropdownMenuRadioItem value="archived">
                            <Archive size={15} />
                            Archived Chats
                        </DropdownMenuRadioItem>
                    )}
                    {(filters.data?.sessions || filter.sessions) && (
                        <DropdownMenuRadioItem value="sessions">
                            <Layers size={15} />
                            Other sessions
                        </DropdownMenuRadioItem>
                    )}
                </DropdownMenuRadioGroup>
            </DropdownMenuContent>
        </DropdownMenu>
    )
}

/**
 * Narrows the list: to one place, among the sessions of other places, and to what needs a look. Each shows only when
 * it would change the list, or is on.
 */
export function ChatChips({
    workspace,
    filter,
    setFilter,
    attention,
}: {
    workspace: string
    filter: SessionFilter
    setFilter: (filter: SessionFilter) => void
    /** Something in the list ended badly. */
    attention: boolean
}) {
    const filters = useQuery(sessionFiltersOptions(workspace))
    const places = filters.data?.places ?? []
    const byPlace = !!filter.sessions && (places.length > 1 || !!filter.surface)
    const byAttention = attention || !!filter.attention
    if (!byPlace && !byAttention) return null
    return (
        <div className="flex flex-wrap gap-1.5 px-0.5">
            {byPlace && (
                <DropdownMenu>
                    <DropdownMenuTrigger
                        render={
                            <Button
                                size="xs"
                                variant={filter.surface ? "secondary" : "outline"}
                                aria-label="Place"
                            />
                        }
                    >
                        {places.find((one) => one.surface === filter.surface)?.place ??
                            "Every place"}
                        <ChevronDown />
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="start" className="w-auto min-w-40">
                        <DropdownMenuRadioGroup
                            value={filter.surface ?? ""}
                            onValueChange={(surface) =>
                                setFilter({ ...filter, surface: surface || undefined })
                            }
                        >
                            <DropdownMenuRadioItem value="">Every place</DropdownMenuRadioItem>
                            {places.map((one) => (
                                <DropdownMenuRadioItem key={one.surface} value={one.surface}>
                                    {one.place}
                                </DropdownMenuRadioItem>
                            ))}
                        </DropdownMenuRadioGroup>
                    </DropdownMenuContent>
                </DropdownMenu>
            )}
            {byAttention && (
                <Button
                    size="xs"
                    variant={filter.attention ? "secondary" : "outline"}
                    aria-pressed={!!filter.attention}
                    onClick={() =>
                        setFilter({ ...filter, attention: filter.attention ? undefined : true })
                    }
                >
                    Needs attention
                </Button>
            )}
        </div>
    )
}
