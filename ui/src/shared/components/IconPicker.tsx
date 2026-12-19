import { Input, cn } from "@kam/ui"
import { WorkflowIcon } from "@kam/ui/workflow"
import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import { iconsOptions } from "../api/hooks/projects"
import { ErrorText } from "./ErrorText"

const choice = cn(
    "grid size-8 place-items-center rounded-[7px] border border-line text-muted hover:border-primary hover:bg-primary/12 aria-pressed:border-primary aria-pressed:bg-primary/12",
)

/** Picks one of kam's icons, in groups, found by name or everyday words: "test" finds the flask. */
export function IconPicker({
    value,
    color,
    choose,
}: {
    value: string
    color?: string
    choose: (icon: string) => void
}) {
    const icons = useQuery(iconsOptions())
    const [search, setSearch] = useState("")
    const words = search.trim().toLowerCase()
    const found = (icons.data ?? []).filter(
        (one) => !words || (one.name + " " + one.words).toLowerCase().includes(words),
    )
    const groups = [...new Set(found.map((one) => one.group))]
    return (
        <div className="grid gap-2">
            <Input
                type="search"
                aria-label="Search icons"
                placeholder="Search icons…"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
            />
            <ErrorText error={icons.error} />
            <div className="grid max-h-64 gap-2 overflow-y-auto pr-1">
                {groups.map((group) => (
                    <section key={group} aria-label={group}>
                        <h3 className="mb-1 text-xs font-medium text-muted">{group}</h3>
                        <div className="flex flex-wrap gap-1.5">
                            {found
                                .filter((one) => one.group === group)
                                .map((one) => (
                                    <button
                                        type="button"
                                        key={one.name}
                                        className={choice}
                                        title={one.name + ": " + one.words}
                                        aria-label={"Icon " + one.name}
                                        aria-pressed={value === one.name}
                                        onClick={() => choose(one.name)}
                                    >
                                        <WorkflowIcon
                                            icon={one.name}
                                            color={value === one.name ? color : undefined}
                                        />
                                    </button>
                                ))}
                        </div>
                    </section>
                ))}
                {icons.data && !found.length && (
                    <p className="text-sm text-muted">No icon matches “{search}”.</p>
                )}
            </div>
        </div>
    )
}
