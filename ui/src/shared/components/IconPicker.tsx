import { SearchInput, cn } from "@kam/ui"
import { WorkflowIcon } from "@kam/ui/workflow"
import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import { iconsOptions } from "../api/hooks/projects"
import { ErrorText } from "./ErrorText"

const choice = cn(
    "grid size-8 place-items-center rounded-[7px] border border-line text-ink-faint hover:border-primary hover:bg-primary/12 aria-pressed:border-primary aria-pressed:bg-primary/12",
)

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
            <SearchInput
                aria-label="Search icons"
                placeholder="Search icons…"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
            />
            <ErrorText error={icons.error} />
            {/* In a popover the list scrolls by itself; in a dialog the dialog's body does. */}
            <div className="slim-scrollbar grid gap-2 pr-1 not-in-data-dialog-frame:max-h-80 not-in-data-dialog-frame:overflow-y-auto">
                {groups.map((group) => (
                    <section key={group} aria-label={group}>
                        <h3 className="mb-1 text-xs font-medium text-ink-faint">{group}</h3>
                        <div className="grid grid-cols-8 justify-items-center gap-1.5">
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
                    <p className="text-sm text-ink-faint">No icon matches “{search}”.</p>
                )}
            </div>
        </div>
    )
}
