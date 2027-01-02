import { Label, RadioGroup, RadioGroupItem, SearchInput, cn } from "@kam/ui"
import { WorkflowIcon } from "@kam/ui/workflow"
import { useId, useState, type KeyboardEvent } from "react"
import { referenceState, type RelatedItem } from "../../boardDisplay"
import { RelationIcon } from "../../RelationIcon"
import { usePanel } from "./context"
import { relationNames, type RelationKind } from "./relationKinds"

/** The six kinds as small rows to pick from at once; arrows move between them. */
export function RelationKinds({
    kind,
    choose,
}: {
    kind: RelationKind
    choose: (kind: RelationKind) => void
}) {
    const title = useId()
    return (
        <div className="grid gap-1.5">
            <span id={title} className="text-sm font-medium">
                Relationship
            </span>
            <RadioGroup
                aria-labelledby={title}
                value={kind}
                onValueChange={(value) => choose(value as RelationKind)}
                className="grid-cols-3 gap-1.5 max-sm:grid-cols-2"
            >
                {Object.entries(relationNames).map(([value, name]) => (
                    <Label
                        key={value}
                        className="flex h-ctl-sm cursor-pointer items-center gap-2 rounded-md border border-line px-2 text-sm font-normal hover:bg-hover has-focus-visible:ring-2 has-focus-visible:ring-primary has-data-checked:border-primary has-data-checked:bg-primary-soft"
                    >
                        <RadioGroupItem value={value} className="sr-only" />
                        <RelationIcon label={name} size={15} />
                        {name}
                    </Label>
                ))}
            </RadioGroup>
        </div>
    )
}

/**
 * The item to relate: a search, then the items found as a list that grows to a set height and scrolls. A click or
 * Enter on a row picks it.
 */
export function RelationTarget({
    rows,
    chosen,
    choose,
    onSearch,
}: {
    rows: RelatedItem[]
    chosen: string
    choose: (id: string) => void
    onSearch: (text: string) => void
}) {
    const { projectKey, states } = usePanel()
    const list = useId()
    const [search, setSearch] = useState("")
    const [active, setActive] = useState(0)
    const key = (row: RelatedItem) => (row.projectKey ?? projectKey) + "-" + row.number
    const words = search.trim().toLowerCase()
    const shown = rows.filter(
        (row) => !words || (key(row) + " " + row.title).toLowerCase().includes(words),
    )
    function keys(event: KeyboardEvent) {
        if (event.key === "ArrowDown") setActive(Math.min(active + 1, shown.length - 1))
        else if (event.key === "ArrowUp") setActive(Math.max(active - 1, 0))
        else if (event.key === "Enter" && shown[active] && shown[active].id !== chosen)
            choose(shown[active].id)
        else return
        event.preventDefault()
    }
    const activeId = shown[active] ? list + "-" + shown[active].id : undefined
    return (
        <div className="grid gap-1.5">
            <Label htmlFor={list + "-search"}>Related item</Label>
            <SearchInput
                id={list + "-search"}
                placeholder="Search by key or title"
                aria-controls={list}
                aria-activedescendant={activeId}
                value={search}
                onKeyDown={keys}
                onChange={(event) => {
                    setSearch(event.target.value)
                    setActive(0)
                    onSearch(event.target.value)
                }}
            />
            <div
                id={list}
                role="listbox"
                aria-label="Items"
                className="slim-scrollbar grid max-h-80 content-start overflow-y-auto"
            >
                {shown.map((row, at) => (
                    // oxlint-disable-next-line jsx-a11y/click-events-have-key-events -- the search field above takes the arrows and Enter
                    <div
                        key={row.id}
                        id={list + "-" + row.id}
                        role="option"
                        tabIndex={-1}
                        aria-selected={row.id === chosen}
                        className={cn(
                            "flex h-row min-w-0 cursor-default items-center gap-2.5 rounded-md px-2 text-sm hover:bg-hover",
                            at === active && "bg-hover",
                            row.id === chosen && "bg-primary-soft text-primary-text",
                        )}
                        onPointerMove={() => setActive(at)}
                        onClick={() => choose(row.id)}
                    >
                        <WorkflowIcon {...referenceState(row, states)} />
                        <span className="shrink-0 text-xs text-ink-faint tabular-nums">
                            {key(row)}
                        </span>
                        <span className="min-w-0 flex-1 truncate" title={row.title}>
                            {row.title}
                        </span>
                    </div>
                ))}
                {!shown.length && (
                    <p className="px-2 py-3 text-sm text-ink-faint">No item matches.</p>
                )}
            </div>
        </div>
    )
}
