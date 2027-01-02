import { cn } from "@kam/ui"

const dots = ["bg-dot-1", "bg-dot-2", "bg-dot-3", "bg-dot-4", "bg-dot-5", "bg-dot-6"]

/** The same project keeps its colour wherever it is in the list. */
const dotOf = (key: string) => dots[[...key].reduce((sum, c) => sum + c.charCodeAt(0), 0) % 6]

/** A project's mark: the first letter of its name on its own colour, as in the side bar. */
export function ProjectTile({ project }: { project: { key: string; name: string } }) {
    return (
        <span
            aria-hidden
            className={cn(
                "grid size-4 shrink-0 place-items-center rounded-sm text-xs leading-none font-semibold text-brand-face",
                dotOf(project.key),
            )}
        >
            {project.name.slice(0, 1).toUpperCase()}
        </span>
    )
}
