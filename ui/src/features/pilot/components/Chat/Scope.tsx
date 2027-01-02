import {
    Button,
    DropdownMenu,
    DropdownMenuCheckboxItem,
    DropdownMenuContent,
    DropdownMenuGroup,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from "@kam/ui"
import { ChevronDown, FolderKanban } from "@kam/ui/icons"

function named(names?: string[]) {
    if (!names) return "All projects"
    if (names.length === 1) return names[0]
    return names.length + " projects"
}

type Project = { key: string; name: string; archived: boolean }

/** One project to tick, with its key, since two projects may share a name. */
function ProjectChoice({
    project,
    on,
    toggle,
}: {
    project: Project
    on: boolean
    toggle: (key: string) => void
}) {
    return (
        <DropdownMenuCheckboxItem checked={on} onCheckedChange={() => toggle(project.key)}>
            <span className="truncate">{project.name}</span>
            <span className="ml-auto shrink-0 text-xs text-ink-faint tabular-nums">
                {project.key}
            </span>
        </DropdownMenuCheckboxItem>
    )
}

/** `null` is every project this person can read. */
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
    projects: Project[]
}) {
    const names = value?.map((key) => projects.find((p) => p.key === key)?.name ?? key)
    const toggle = (key: string) => {
        const next = value?.includes(key)
            ? value.filter((each) => each !== key)
            : [...(value ?? []), key]
        change(next.length ? next : null)
    }
    const archived = projects.filter((p) => p.archived)
    return (
        <DropdownMenu>
            <DropdownMenuTrigger
                render={
                    <Button
                        variant="ghost"
                        size="sm"
                        className="max-w-55 min-w-0 font-normal text-ink-faint"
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
                <p className="px-2 py-1.5 text-xs text-ink-faint">
                    Where Pilot may look from the next question on. It can always read the wiki.
                </p>
                <DropdownMenuCheckboxItem checked={!value} onCheckedChange={() => change(null)}>
                    All projects I can open
                </DropdownMenuCheckboxItem>
                {projects
                    .filter((p) => !p.archived)
                    .map((project) => (
                        <ProjectChoice
                            key={project.key}
                            project={project}
                            on={!!value?.includes(project.key)}
                            toggle={toggle}
                        />
                    ))}
                {archived.length > 0 && (
                    <DropdownMenuGroup>
                        <DropdownMenuSeparator />
                        <DropdownMenuLabel>Archived</DropdownMenuLabel>
                        {archived.map((project) => (
                            <ProjectChoice
                                key={project.key}
                                project={project}
                                on={!!value?.includes(project.key)}
                                toggle={toggle}
                            />
                        ))}
                    </DropdownMenuGroup>
                )}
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
