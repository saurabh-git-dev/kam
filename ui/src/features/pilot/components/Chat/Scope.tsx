import {
    Button,
    DropdownMenu,
    DropdownMenuCheckboxItem,
    DropdownMenuContent,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from "@kam/ui"
import { ChevronDown, FolderKanban } from "@kam/ui/icons"

function named(names?: string[]) {
    if (!names) return "All projects"
    if (names.length === 1) return names[0]
    return names.length + " projects"
}

/** Which projects a chat may look in. `null` is every project this person can read. */
export function Scope({
    value,
    change,
    readOnly,
    setReadOnly,
    projects,
}: {
    value: string[] | null
    change: (next: string[] | null) => void
    readOnly: boolean
    setReadOnly: (next: boolean) => void
    projects: { key: string; name: string }[]
}) {
    const names = value?.map((key) => projects.find((p) => p.key === key)?.name ?? key)
    return (
        <DropdownMenu>
            <DropdownMenuTrigger
                render={
                    <Button
                        variant="ghost"
                        size="sm"
                        className="max-w-55 min-w-0 font-normal text-muted"
                        aria-label={"Projects Pilot may use: " + (names?.join(", ") ?? "all")}
                    />
                }
            >
                <FolderKanban />
                <span className="truncate">
                    {named(names)}
                    {readOnly && " · read only"}
                </span>
                <ChevronDown />
            </DropdownMenuTrigger>
            <DropdownMenuContent className="z-50 w-72" align="start">
                <p className="px-2 py-1.5 text-xs text-muted">
                    Where Pilot may look from the next question on. It can always read the wiki.
                </p>
                <DropdownMenuCheckboxItem checked={!value} onCheckedChange={() => change(null)}>
                    All projects I can open
                </DropdownMenuCheckboxItem>
                {projects.map((project) => {
                    const on = !!value?.includes(project.key)
                    return (
                        <DropdownMenuCheckboxItem
                            key={project.key}
                            checked={on}
                            onCheckedChange={() => {
                                const next = on
                                    ? value!.filter((key) => key !== project.key)
                                    : [...(value ?? []), project.key]
                                change(next.length ? next : null)
                            }}
                        >
                            <span className="truncate">{project.name}</span>
                        </DropdownMenuCheckboxItem>
                    )
                })}
                <DropdownMenuSeparator />
                <DropdownMenuCheckboxItem
                    checked={!readOnly}
                    onCheckedChange={() => setReadOnly(!readOnly)}
                >
                    May suggest changes
                </DropdownMenuCheckboxItem>
            </DropdownMenuContent>
        </DropdownMenu>
    )
}
